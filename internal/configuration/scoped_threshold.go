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

package configuration

import (
	"errors"
	"fmt"
	"go/token"
	"strconv"
	"strings"
	"unicode"

	"github.com/spf13/viper"
)

// Supported metrics for scoped quality-gate thresholds.
const (
	ThresholdMetricEfficacy       = "efficacy"
	ThresholdMetricMutantCoverage = "mutant-coverage"
)

// ScopedThreshold defines a minimum efficacy or mutant-coverage percentage for
// an exact Go package import path or qualified function (Name or Type.Method).
// A Minimum of 0 disables the rule.
type ScopedThreshold struct {
	Package  string
	Function string
	Metric   string
	Minimum  float64
}

// Scope returns the exact package or package#function identifier of r.
func (r ScopedThreshold) Scope() string {
	if r.Function == "" {
		return r.Package
	}

	return r.Package + "#" + r.Function
}

// ParseScopedThreshold parses one scoped threshold rule of the form:
//
//	<package-import-path>[#<Function-or-Type.Method>]=<efficacy|mutant-coverage>:<minimum>
//
// Full Windows reserved-name validation of the package import path uses
// gomodule.CheckImportPath at the command boundary.
func ParseScopedThreshold(raw string) (ScopedThreshold, error) {
	if raw == "" {
		return ScopedThreshold{}, errors.New("empty rule")
	}
	if hasSpaceOrControl(raw) {
		return ScopedThreshold{}, errors.New("rule must not contain whitespace or control characters")
	}
	scopePart, rulePart, ok := strings.Cut(raw, "=")
	if !ok || strings.Contains(rulePart, "=") {
		return ScopedThreshold{}, errors.New("expected exactly one '=' between scope and metric:minimum")
	}
	metric, minStr, ok := strings.Cut(rulePart, ":")
	if !ok || strings.Contains(minStr, ":") {
		return ScopedThreshold{}, errors.New("expected exactly one ':' between metric and minimum")
	}
	if metric != ThresholdMetricEfficacy && metric != ThresholdMetricMutantCoverage {
		return ScopedThreshold{}, fmt.Errorf(
			"unknown metric %q; use %q or %q",
			metric, ThresholdMetricEfficacy, ThresholdMetricMutantCoverage,
		)
	}
	minimum, err := strconv.ParseFloat(minStr, 64)
	if err != nil {
		return ScopedThreshold{}, fmt.Errorf("%q is not a number", minStr)
	}
	if err := checkPercentageValue(minimum); err != nil {
		return ScopedThreshold{}, err
	}
	pkg, fn, err := parseScopeSelector(scopePart)
	if err != nil {
		return ScopedThreshold{}, err
	}

	return ScopedThreshold{
		Package:  pkg,
		Function: fn,
		Metric:   metric,
		Minimum:  minimum,
	}, nil
}

// ParseScopedThresholds parses raw rules and rejects duplicates with the same
// (Package, Function, Metric) tuple. Returned errors name the configuration key
// and zero-based item index.
func ParseScopedThresholds(raw []string) ([]ScopedThreshold, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	type ruleKey struct {
		pkg    string
		fn     string
		metric string
	}
	seen := make(map[ruleKey]int, len(raw))
	rules := make([]ScopedThreshold, 0, len(raw))
	var errs []error
	for i, item := range raw {
		rule, err := ParseScopedThreshold(item)
		if err != nil {
			errs = append(errs, scopedItemError(i, item, err))

			continue
		}
		key := ruleKey{pkg: rule.Package, fn: rule.Function, metric: rule.Metric}
		if prev, dup := seen[key]; dup {
			errs = append(errs, scopedItemError(i, item, fmt.Errorf(
				"duplicate rule for scope %q and metric %q (already set at item #%d)",
				rule.Scope(), rule.Metric, prev,
			)))

			continue
		}
		seen[key] = i
		rules = append(rules, rule)
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}

	return rules, nil
}

// checkScopedThresholds validates the raw Viper value of
// UnleashThresholdScopesKey, rejecting non-string slice items before string
// conversion can mask their type.
func checkScopedThresholds() []error {
	v := viper.Get(UnleashThresholdScopesKey)
	if v == nil {
		return nil
	}
	if items, ok := v.([]any); ok {
		var errs []error
		raw := make([]string, 0, len(items))
		for i, item := range items {
			s, isStr := item.(string)
			if !isStr {
				errs = append(errs, invalidValue(
					UnleashThresholdScopesKey,
					fmt.Errorf("item #%d %v (%T) is not a string", i, item, item),
				))

				continue
			}
			raw = append(raw, s)
		}
		if len(errs) > 0 {
			return errs
		}
		if _, err := ParseScopedThresholds(raw); err != nil {
			return []error{err}
		}

		return nil
	}
	if _, err := ParseScopedThresholds(viper.GetStringSlice(UnleashThresholdScopesKey)); err != nil {
		return []error{err}
	}

	return nil
}

func scopedItemError(index int, raw string, err error) error {
	return invalidValue(UnleashThresholdScopesKey, fmt.Errorf("item #%d (%q): %w", index, raw, err))
}

func hasSpaceOrControl(s string) bool {
	for _, r := range s {
		if r <= 0x20 || r == 0x7f || unicode.IsSpace(r) || unicode.IsControl(r) {
			return true
		}
	}

	return false
}

func parseScopeSelector(scopePart string) (pkg, fn string, err error) {
	pkg, fn, hasFunc := strings.Cut(scopePart, "#")
	if hasFunc && strings.Contains(fn, "#") {
		return "", "", errors.New("expected at most one '#' between package and function")
	}
	if err := checkBasicImportPath(pkg); err != nil {
		return "", "", fmt.Errorf("invalid package path %q: %w", pkg, err)
	}
	if !hasFunc {
		return pkg, "", nil
	}
	if fn == "" {
		return "", "", errors.New("empty function name after '#'")
	}
	if err := checkQualifiedFuncName(fn); err != nil {
		return "", "", fmt.Errorf("invalid function selector %q: %w", fn, err)
	}

	return pkg, fn, nil
}

// checkBasicImportPath checks the structural import-path rules that do not
// require golang.org/x/mod's Windows reserved-name tables. The CLI also calls
// gomodule.CheckImportPath before execution.
func checkBasicImportPath(p string) error {
	if p == "" {
		return errors.New("empty path")
	}
	if p[0] == '-' {
		return errors.New("leading dash")
	}
	if strings.HasPrefix(p, "/") || strings.HasSuffix(p, "/") {
		return errors.New("must not start or end with '/'")
	}
	if strings.Contains(p, "//") {
		return errors.New("double slash")
	}
	for elem := range strings.SplitSeq(p, "/") {
		if err := checkImportPathElem(elem); err != nil {
			return err
		}
	}

	return nil
}

func checkImportPathElem(elem string) error {
	if elem == "" {
		return errors.New("empty path element")
	}
	if strings.Count(elem, ".") == len(elem) {
		return fmt.Errorf("invalid path element %q", elem)
	}
	if strings.HasSuffix(elem, ".") {
		return errors.New("trailing dot in path element")
	}
	for i := range len(elem) {
		if !isImportPathByte(elem[i]) {
			return fmt.Errorf("invalid character %q", elem[i])
		}
	}

	return nil
}

func isImportPathByte(b byte) bool {
	switch {
	case b >= 'a' && b <= 'z':
		return true
	case b >= 'A' && b <= 'Z':
		return true
	case b >= '0' && b <= '9':
		return true
	case b == '-', b == '.', b == '_', b == '~', b == '+':
		return true
	default:
		return false
	}
}

func checkQualifiedFuncName(fn string) error {
	first, second, hasDot := strings.Cut(fn, ".")
	if !hasDot {
		if !token.IsIdentifier(fn) {
			return errors.New("expected a Go identifier or Type.Method")
		}

		return nil
	}
	if strings.Contains(second, ".") {
		return errors.New("expected at most one '.' in Type.Method")
	}
	if !token.IsIdentifier(first) || !token.IsIdentifier(second) {
		return errors.New("expected valid Go identifiers in Type.Method")
	}

	return nil
}
