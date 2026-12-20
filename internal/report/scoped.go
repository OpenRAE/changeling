/*
 * Copyright 2026 The Gremlins Authors
 *
 *    Licensed under the Apache License, Version 2.0 (the "License");
 *    you may not use this file except in compliance with the License.
 *    You may obtain a copy of the License at
 *
 *        http://www.apache.org/licenses/LICENSE-2.0
 *
 *    Unless required by applicable law or agreed to in writing, software
 *    distributed under the License is distributed on an "AS IS" BASIS,
 *    WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 *    See the License for the specific language governing permissions and
 *    limitations under the License.
 */

package report

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strconv"

	"github.com/OpenRAE/changeling/internal/configuration"
	"github.com/OpenRAE/changeling/internal/log"
	"github.com/OpenRAE/changeling/internal/mutator"
)

// statusCounts tracks per-status mutant counts for either the overall run or
// one scoped threshold.
type statusCounts struct {
	killed     int
	lived      int
	timedOut   int
	memErrors  int
	notCovered int
	skipped    int
	notViable  int
	runnable   int
	equivalent int
}

func (c *statusCounts) add(status mutator.Status) {
	switch status {
	case mutator.Killed:
		c.killed++
	case mutator.Lived:
		c.lived++
	case mutator.NotCovered:
		c.notCovered++
	case mutator.Skipped:
		c.skipped++
	case mutator.TimedOut:
		c.timedOut++
	case mutator.MemoryError:
		c.memErrors++
	case mutator.NotViable:
		c.notViable++
	case mutator.Runnable:
		c.runnable++
	case mutator.Equivalent:
		c.equivalent++
	default:
	}
}

func (c *statusCounts) total() int {
	return c.killed + c.lived + c.notCovered + c.timedOut +
		c.memErrors + c.notViable + c.skipped + c.equivalent + c.runnable
}

func (c *statusCounts) assessed() int {
	return c.killed + c.lived
}

// scores computes the efficacy and mutant-coverage percentages using the
// existing report rules.
func (c *statusCounts) scores(dryRun bool) (efficacy, coverage float64) {
	if !dryRun {
		if c.killed > 0 {
			efficacy = float64(c.killed) / float64(c.killed+c.lived) * 100
		}
		if c.killed+c.lived > 0 {
			coverage = float64(c.killed+c.lived) / float64(c.killed+c.lived+c.notCovered) * 100
		}
	} else if c.runnable > 0 {
		coverage = float64(c.runnable) / float64(c.runnable+c.notCovered) * 100
	}

	return efficacy, coverage
}

type scopedOutcome struct {
	summary string
	detail  string
	metric  string
	failed  bool
}

type scopeKey struct {
	pkg string
	fn  string
}

func (r *reportStatus) evaluateScopedThresholds() ([]scopedOutcome, error) {
	raw := configuration.Get[[]string](configuration.UnleashThresholdScopesKey)
	if len(raw) == 0 {
		return nil, nil
	}
	rules, err := configuration.ParseScopedThresholds(raw)
	if err != nil {
		return nil, err
	}
	if len(rules) == 0 {
		return nil, nil
	}

	hasActive := false
	for _, rule := range rules {
		if rule.Minimum > 0 {
			hasActive = true

			break
		}
	}

	dryRun := r.isDryRun()
	countsByScope, err := r.groupScopedCounts(hasActive)
	if err != nil {
		return nil, err
	}

	outcomes := make([]scopedOutcome, 0, len(rules))
	for _, rule := range rules {
		counts := countsByScope[scopeKey{pkg: rule.Package, fn: rule.Function}]
		outcomes = append(outcomes, evalScopedRule(rule, counts, dryRun))
	}

	return outcomes, nil
}

func (r *reportStatus) groupScopedCounts(requireValidMetadata bool) (map[scopeKey]statusCounts, error) {
	counts := make(map[scopeKey]statusCounts)
	if len(r.mutants) == 0 {
		return counts, nil
	}
	if requireValidMetadata && r.module == "" {
		return nil, errors.New("scoped thresholds require a non-empty module path")
	}

	for i, m := range r.mutants {
		pkg, err := mutantPackage(r.module, m.ModuleFile)
		if err != nil {
			if requireValidMetadata {
				return nil, fmt.Errorf("scoped thresholds: mutant #%d: %w", i, err)
			}

			continue
		}
		if m.Function != nil && *m.Function == "" {
			if requireValidMetadata {
				return nil, fmt.Errorf(
					"scoped thresholds: mutant #%d: empty function string; use nil outside functions", i,
				)
			}

			continue
		}

		pk := scopeKey{pkg: pkg}
		pc := counts[pk]
		pc.add(m.Status)
		counts[pk] = pc

		if m.Function != nil {
			fk := scopeKey{pkg: pkg, fn: *m.Function}
			fc := counts[fk]
			fc.add(m.Status)
			counts[fk] = fc
		}
	}

	return counts, nil
}

func mutantPackage(module, moduleFile string) (string, error) {
	if module == "" {
		return "", errors.New("module path is empty")
	}
	if moduleFile == "" || moduleFile == "." || !fs.ValidPath(moduleFile) {
		return "", fmt.Errorf("invalid module-relative file %q", moduleFile)
	}
	dir := path.Dir(moduleFile)
	if dir == "." {
		return module, nil
	}

	return module + "/" + dir, nil
}

func evalScopedRule(rule configuration.ScopedThreshold, counts statusCounts, dryRun bool) scopedOutcome {
	scope := strconv.Quote(rule.Scope())
	total := counts.total()
	assessed := counts.assessed()
	eff, cov := counts.scores(dryRun)
	score := eff
	if rule.Metric == configuration.ThresholdMetricMutantCoverage {
		score = cov
	}
	minStr := formatThresholdPercent(rule.Minimum)

	switch {
	case rule.Minimum == 0:
		return scopedOutcome{
			metric:  rule.Metric,
			summary: fmt.Sprintf("%s %s: disabled (matching: %d, assessed: %d)", scope, rule.Metric, total, assessed),
		}
	case dryRun:
		return evalDryRunScopedRule(rule, scope, total, score, minStr)
	case total == 0:
		return scopedOutcome{
			metric: rule.Metric,
			failed: true,
			summary: fmt.Sprintf(
				"%s %s: FAILED no matching mutants (min: %s%%, matching: 0, assessed: 0)",
				scope, rule.Metric, minStr,
			),
			detail: fmt.Sprintf(
				"scope %s %s: no matching mutants (min: %s%%, matching: 0, assessed: 0)",
				scope, rule.Metric, minStr,
			),
		}
	case counts.skipped+counts.equivalent == total:
		return scopedOutcome{
			metric: rule.Metric,
			summary: fmt.Sprintf(
				"%s %s: not assessed (only skipped or equivalent; min: %s%%, matching: %d, assessed: 0)",
				scope, rule.Metric, minStr, total,
			),
		}
	case score < rule.Minimum:
		obsStr, cmpMinStr := formatPercentPair(score, rule.Minimum)

		return scopedOutcome{
			metric: rule.Metric,
			failed: true,
			summary: fmt.Sprintf(
				"%s %s: FAILED %s%% < %s%% (matching: %d, assessed: %d)",
				scope, rule.Metric, obsStr, cmpMinStr, total, assessed,
			),
			detail: fmt.Sprintf(
				"scope %s %s below threshold: %s%% < %s%% (matching: %d, assessed: %d)",
				scope, rule.Metric, obsStr, cmpMinStr, total, assessed,
			),
		}
	default:
		obsStr := formatThresholdPercent(score)

		return scopedOutcome{
			metric: rule.Metric,
			summary: fmt.Sprintf(
				"%s %s: PASSED %s%% (min: %s%%, matching: %d, assessed: %d)",
				scope, rule.Metric, obsStr, minStr, total, assessed,
			),
		}
	}
}

func evalDryRunScopedRule(
	rule configuration.ScopedThreshold, scope string, total int, score float64, minStr string,
) scopedOutcome {
	if total == 0 {
		return scopedOutcome{
			metric:  rule.Metric,
			summary: fmt.Sprintf("%s %s: dry run, no matching mutants (min: %s%%)", scope, rule.Metric, minStr),
		}
	}
	if rule.Metric == configuration.ThresholdMetricMutantCoverage {
		return scopedOutcome{
			metric: rule.Metric,
			summary: fmt.Sprintf(
				"%s %s: dry run, %s%% (matching: %d, min: %s%%)",
				scope, rule.Metric, formatThresholdPercent(score), total, minStr,
			),
		}
	}

	return scopedOutcome{
		metric:  rule.Metric,
		summary: fmt.Sprintf("%s %s: dry run, not assessed (matching: %d, min: %s%%)", scope, rule.Metric, total, minStr),
	}
}

func (*reportStatus) logScopedOutcomes(outcomes []scopedOutcome) {
	if len(outcomes) == 0 {
		return
	}
	log.Infoln("Scoped thresholds:")
	for _, o := range outcomes {
		log.Infof("  %s\n", o.summary)
	}
}

func formatThresholdPercent(v float64) string {
	return fmt.Sprintf("%.2f", v)
}

// formatPercentPair formats observed and minimum percentages with two decimals
// unless rounding would make a failing comparison appear equal.
func formatPercentPair(observed, minimum float64) (obsStr, minStr string) {
	obsStr = formatThresholdPercent(observed)
	minStr = formatThresholdPercent(minimum)
	if obsStr == minStr && observed < minimum {
		return strconv.FormatFloat(observed, 'f', 6, 64), strconv.FormatFloat(minimum, 'f', -1, 64)
	}

	return obsStr, minStr
}
