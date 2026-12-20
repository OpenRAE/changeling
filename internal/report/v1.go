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
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/OpenRAE/changeling/internal/configuration"
	"github.com/OpenRAE/changeling/internal/execution"
	"github.com/OpenRAE/changeling/internal/mutator"
	"github.com/OpenRAE/changeling/internal/report/internal"
)

const (
	v1SchemaVersion  = 1
	mutantIDV1Prefix = "gremlins-mutant-v1:"
	sha256HexLen     = 64
)

// Symbolic edit kinds shared by persistent mutant IDs and opt-in edit text.
const (
	EditReplaceToken   = "replace_token"
	EditDoubleNegation = "double_negation"
	EditAddReturn      = "add_return"
)

// Actual execution methods reported for a mutant.
const (
	ExecutionNone     = "none"
	ExecutionGoTest   = "go_test"
	ExecutionSchemata = "schemata"
)

// Test selection modes reported for a mutant.
const (
	SelectionSelected    = "selected"
	SelectionWholeSuites = "whole_suites"
	SelectionNotRun      = "not_run"
	SelectionUnknown     = "unknown"
)

// Assessment states and closed reason codes for json-v1 reports.
const (
	assessmentPassed      = "passed"
	assessmentFailed      = "failed"
	assessmentNotAssessed = "not_assessed"

	reasonThresholdsMet           = "thresholds_met"
	reasonNoThresholds            = "no_thresholds_configured"
	reasonEfficacyBelowThreshold  = "efficacy_below_threshold"
	reasonCoverageBelowThreshold  = "mutations_coverage_below_threshold"
	reasonDryRun                  = "dry_run"
	reasonEmptySelection          = "empty_selection"
	reasonOnlySkippedOrEquivalent = "only_skipped_or_equivalent"
)

// Range is the physical source span of a mutant in its file. Lines and byte
// columns are one-based, byte offsets are zero-based, and the end is
// exclusive. //line directives do not change these coordinates.
type Range struct {
	StartLine   int
	StartColumn int
	StartOffset int
	EndLine     int
	EndColumn   int
	EndOffset   int
}

// EditText holds the opt-in original range text and semantic replacement text
// of one mutant.
type EditText struct {
	Kind        string
	Original    string
	Replacement string
}

// TestSelection records the actual package scope and known test names of a
// mutant test invocation.
type TestSelection struct {
	Mode     string
	Packages []string
	Tests    []string
}

// Execution records how a mutant ran, its measured test-invocation duration,
// and its test selection. Elapsed is nil when no test process ran.
type Execution struct {
	Elapsed       *time.Duration
	Method        string
	TestSelection TestSelection
}

// Scope records the effective selection and requested execution modes of an
// unleash run, without host paths, credentials, or raw configuration maps.
type Scope struct {
	ScanDir          string
	Diff             string
	IncludeFiles     []string
	IncludeFunctions []string
	ExcludeFiles     []string
	MutationTypes    []string
	Tags             []string
	CoverPackages    []string
	DryRun           bool
	Descartes        bool
	Integration      bool
	Schemata         bool
	TestSelection    bool
	CrossPackage     bool
}

type assessmentDecision struct {
	err    error
	scoped []scopedOutcome
	wire   internal.V1Assessment
}

func effectiveOutputFormat() (string, error) {
	format := configuration.Get[string](configuration.UnleashOutputFormatKey)
	if format == "" {
		return configuration.OutputFormatJSON, nil
	}
	switch format {
	case configuration.OutputFormatJSON, configuration.OutputFormatJSONV1:
		return format, nil
	default:
		return "", fmt.Errorf("unsupported output format %q", format)
	}
}

type resultLimit struct {
	name     string
	observed int
	limit    int
	isMin    bool
}

// checkResultLimits evaluates the configured inconclusive-result maxima and
// minimum assessed count in a fixed order and returns one message per failure.
func (r *reportStatus) checkResultLimits() []string {
	limits := []resultLimit{
		{
			name:     "max-timeouts",
			observed: r.timedOut,
			limit:    configuration.GetIntOr(configuration.UnleashThresholdMaxTimeoutsKey, configuration.MaxLimitDisabled),
		},
		{
			name:     "max-memory-errors",
			observed: r.memErrors,
			limit:    configuration.GetIntOr(configuration.UnleashThresholdMaxMemoryErrorsKey, configuration.MaxLimitDisabled),
		},
		{
			name:     "max-not-viable",
			observed: r.notViable,
			limit:    configuration.GetIntOr(configuration.UnleashThresholdMaxNotViableKey, configuration.MaxLimitDisabled),
		},
		{
			name:     "min-assessed",
			observed: r.killed + r.lived,
			limit:    configuration.Get[int](configuration.UnleashThresholdMinAssessedKey),
			isMin:    true,
		},
	}

	var violations []string
	for _, l := range limits {
		if l.isMin {
			if l.limit > 0 && l.observed < l.limit {
				violations = append(violations, fmt.Sprintf("%s not met: %d < %d", l.name, l.observed, l.limit))
			}

			continue
		}
		if l.limit >= 0 && l.observed > l.limit {
			violations = append(violations, fmt.Sprintf("%s exceeded: %d > %d", l.name, l.observed, l.limit))
		}
	}

	return violations
}

// combineGateError returns at most one typed ExitError so errors.As selects
// the highest-precedence code (10 > 11 > 12) while keeping every scoped and
// count-limit failure in the error message.
func combineGateError(
	overallEffFail, overallCovFail bool,
	cov, covThreshold float64,
	scoped []scopedOutcome,
	violations []string,
) error {
	var scopedEffFail, scopedCovFail bool
	var details []string
	for _, o := range scoped {
		if !o.failed {
			continue
		}
		if o.metric == configuration.ThresholdMetricEfficacy {
			scopedEffFail = true
		} else {
			scopedCovFail = true
		}
	}

	var primary *execution.ExitError
	switch {
	case overallEffFail || scopedEffFail:
		primary = execution.NewExitErr(execution.EfficacyThreshold)
	case overallCovFail || scopedCovFail:
		primary = execution.NewExitErr(execution.MutantCoverageThreshold)
	case len(violations) > 0:
		primary = execution.NewExitErr(execution.ResultLimit)
	default:
		return nil
	}

	if overallCovFail && primary.ExitCode() == execution.NewExitErr(execution.EfficacyThreshold).ExitCode() {
		obsStr, minStr := formatPercentPair(cov, covThreshold)
		details = append(details, fmt.Sprintf("overall mutant-coverage below threshold: %s%% < %s%%", obsStr, minStr))
	}
	for _, o := range scoped {
		if o.failed {
			details = append(details, o.detail)
		}
	}
	details = append(details, violations...)
	if len(details) == 0 {
		return primary
	}

	return fmt.Errorf("%w: %s", primary, strings.Join(details, "; "))
}

// decideAssessment evaluates quality thresholds, scoped thresholds, and result
// count limits once, returning the json-v1 overall percentage-threshold
// projection and any gate error.
func (r *reportStatus) decideAssessment() (assessmentDecision, error) {
	scoped, err := r.evaluateScopedThresholds()
	if err != nil {
		return assessmentDecision{}, err
	}

	et := configuration.Get[float64](configuration.UnleashThresholdEfficacyKey)
	ct := configuration.Get[float64](configuration.UnleashThresholdMCoverageKey)
	thresholds := internal.V1Thresholds{
		EfficacyPercent:          et,
		MutationsCoveragePercent: ct,
	}

	if len(r.mutants) == 0 {
		var gateErr error
		if !r.isDryRun() {
			gateErr = combineGateError(false, false, 0, ct, scoped, r.checkResultLimits())
		}

		return assessmentDecision{
			err:    gateErr,
			scoped: scoped,
			wire: internal.V1Assessment{
				State:      assessmentNotAssessed,
				Reason:     reasonEmptySelection,
				Thresholds: thresholds,
			},
		}, nil
	}
	if r.isDryRun() {
		cov := r.mCovered

		return assessmentDecision{
			scoped: scoped,
			wire: internal.V1Assessment{
				State:                    assessmentNotAssessed,
				Reason:                   reasonDryRun,
				MutationsCoveragePercent: &cov,
				Thresholds:               thresholds,
			},
		}, nil
	}

	eff, cov := r.tEfficacy, r.mCovered
	if r.skipped+r.equivalent == len(r.mutants) {
		return assessmentDecision{
			err:    combineGateError(false, false, cov, ct, scoped, r.checkResultLimits()),
			scoped: scoped,
			wire: internal.V1Assessment{
				State:                    assessmentNotAssessed,
				Reason:                   reasonOnlySkippedOrEquivalent,
				TestEfficacyPercent:      &eff,
				MutationsCoveragePercent: &cov,
				Thresholds:               thresholds,
			},
		}, nil
	}

	overallEffFail := et > 0 && eff < et
	overallCovFail := ct > 0 && cov < ct
	state, reason := assessmentPassed, reasonNoThresholds
	switch {
	case overallEffFail:
		state, reason = assessmentFailed, reasonEfficacyBelowThreshold
	case overallCovFail:
		state, reason = assessmentFailed, reasonCoverageBelowThreshold
	case et > 0 || ct > 0:
		reason = reasonThresholdsMet
	default:
	}

	return assessmentDecision{
		err:    combineGateError(overallEffFail, overallCovFail, cov, ct, scoped, r.checkResultLimits()),
		scoped: scoped,
		wire: internal.V1Assessment{
			State:                    state,
			Reason:                   reason,
			TestEfficacyPercent:      &eff,
			MutationsCoveragePercent: &cov,
			Thresholds:               thresholds,
		},
	}, nil
}

func (r *reportStatus) writeEmptyV1Report(assessment internal.V1Assessment) error {
	output := configuration.Get[string](configuration.UnleashOutputKey)
	if output == "" {
		return nil
	}
	if err := r.checkJSONV1Destination(output); err != nil {
		return err
	}

	return r.v1FileReport(output, assessment)
}

func (r *reportStatus) checkJSONV1Destination(jsonOut string) error {
	if err := checkReportDestination(jsonOut); err != nil {
		return err
	}
	htmlOut := configuration.Get[string](configuration.UnleashHTMLReportKey)
	if htmlOut != "" && sameFile(htmlOut, jsonOut) {
		return fmt.Errorf("json report %q: the HTML report uses the same file", jsonOut)
	}
	if err := checkProtectedInputFilename(jsonOut); err != nil {
		return err
	}
	if err := r.checkProtectedModuleFiles(jsonOut); err != nil {
		return err
	}

	return r.checkReportedSourceFiles(jsonOut)
}

func checkProtectedInputFilename(jsonOut string) error {
	if info, err := os.Stat(jsonOut); err == nil && !info.IsDir() {
		base := filepath.Base(jsonOut)
		if strings.HasSuffix(base, ".go") || base == "go.mod" || base == "go.sum" {
			return fmt.Errorf("json report %q: refuses to overwrite input file %s", jsonOut, base)
		}
	}

	return nil
}

func (r *reportStatus) checkProtectedModuleFiles(jsonOut string) error {
	for _, root := range []string{r.moduleRoot, r.sourceDir} {
		if root == "" {
			continue
		}
		for _, protected := range []string{"go.mod", "go.sum"} {
			if sameFile(jsonOut, filepath.Join(root, protected)) {
				return fmt.Errorf("json report %q: the file is %s", jsonOut, protected)
			}
		}
	}

	return nil
}

func (r *reportStatus) checkReportedSourceFiles(jsonOut string) error {
	checked := make(map[string]bool)
	for _, m := range r.mutants {
		for _, candidate := range r.mutantPhysicalPaths(m) {
			if candidate == "" || checked[candidate] {
				continue
			}
			checked[candidate] = true
			if sameFile(jsonOut, candidate) {
				return fmt.Errorf("json report %q: the file is a reported source file", jsonOut)
			}
		}
	}

	return nil
}

func (r *reportStatus) mutantPhysicalPaths(m Completed) [2]string {
	var paths [2]string
	if r.sourceDir != "" && m.Source.File != "" {
		paths[0] = filepath.Join(r.sourceDir, filepath.FromSlash(m.Source.File))
	}
	if r.moduleRoot != "" && m.ModuleFile != "" {
		paths[1] = filepath.Join(r.moduleRoot, filepath.FromSlash(m.ModuleFile))
	}

	return paths
}

func (r *reportStatus) v1FileReport(output string, assessment internal.V1Assessment) error {
	includeEdit := configuration.Get[bool](configuration.UnleashOutputEditTextKey)
	payload, err := r.buildV1Report(assessment, includeEdit)
	if err != nil {
		return fmt.Errorf("json-v1 report: %w", err)
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("impossible to encode the report: %w", err)
	}

	return writeReportFile(output, 0o600, data)
}

func (r *reportStatus) buildV1Report(assessment internal.V1Assessment, includeEdit bool) (internal.V1Report, error) {
	if r.module == "" {
		return internal.V1Report{}, errors.New("module path is empty")
	}
	elapsedSecs := r.rawElapsed.Seconds()
	if elapsedSecs < 0 || math.IsNaN(elapsedSecs) || math.IsInf(elapsedSecs, 0) {
		return internal.V1Report{}, fmt.Errorf("invalid run elapsed time %v", r.rawElapsed)
	}
	scope, err := buildV1Scope(r.scope)
	if err != nil {
		return internal.V1Report{}, err
	}

	seenIDs := make(map[string]bool, len(r.mutants))
	mutants := make([]internal.V1Mutant, 0, len(r.mutants))
	for _, m := range r.mutants {
		vm, err := buildV1Mutant(m, includeEdit, seenIDs)
		if err != nil {
			return internal.V1Report{}, err
		}
		mutants = append(mutants, vm)
	}

	counts := internal.V1Counts{
		Total:       len(mutants),
		Killed:      r.killed,
		Lived:       r.lived,
		NotCovered:  r.notCovered,
		TimedOut:    r.timedOut,
		MemoryError: r.memErrors,
		NotViable:   r.notViable,
		Skipped:     r.skipped,
		Equivalent:  r.equivalent,
		Runnable:    r.runnable,
	}
	sum := counts.Killed + counts.Lived + counts.NotCovered + counts.TimedOut +
		counts.MemoryError + counts.NotViable + counts.Skipped + counts.Equivalent + counts.Runnable
	if sum != counts.Total {
		return internal.V1Report{}, fmt.Errorf("status count sum %d does not equal total %d", sum, counts.Total)
	}

	return internal.V1Report{
		SchemaVersion:  v1SchemaVersion,
		GoModule:       r.module,
		ElapsedSeconds: elapsedSecs,
		Scope:          scope,
		Assessment:     assessment,
		Counts:         counts,
		Mutants:        mutants,
	}, nil
}

func buildV1Scope(s Scope) (internal.V1Scope, error) {
	scanDir := s.ScanDir
	if scanDir == "" {
		scanDir = "."
	}
	if !fs.ValidPath(scanDir) {
		return internal.V1Scope{}, fmt.Errorf("invalid scan_dir %q", scanDir)
	}
	for _, mt := range s.MutationTypes {
		if !isKnownTypeString(mt) {
			return internal.V1Scope{}, fmt.Errorf("unknown mutation type %q in scope", mt)
		}
	}

	return internal.V1Scope{
		ScanDir:          scanDir,
		Diff:             s.Diff,
		IncludeFiles:     nonNilStrings(s.IncludeFiles),
		IncludeFunctions: nonNilStrings(s.IncludeFunctions),
		ExcludeFiles:     nonNilStrings(s.ExcludeFiles),
		MutationTypes:    nonNilStrings(s.MutationTypes),
		Tags:             nonNilStrings(s.Tags),
		CoverPackages:    nonNilStrings(s.CoverPackages),
		DryRun:           s.DryRun,
		Descartes:        s.Descartes,
		Integration:      s.Integration,
		Schemata:         s.Schemata,
		TestSelection:    s.TestSelection,
		CrossPackage:     s.CrossPackage,
	}, nil
}

func validateV1MutantFields(m Completed, seenIDs map[string]bool) error {
	if !validMutantID(m.ID) {
		return fmt.Errorf("invalid mutant id %q", m.ID)
	}
	if seenIDs[m.ID] {
		return fmt.Errorf("duplicate mutant id %q", m.ID)
	}
	seenIDs[m.ID] = true

	if m.ModuleFile == "" || m.ModuleFile == "." || !fs.ValidPath(m.ModuleFile) {
		return fmt.Errorf("mutant %s: invalid module-relative file %q", m.ID, m.ModuleFile)
	}
	if m.Function != nil && *m.Function == "" {
		return fmt.Errorf("mutant %s: empty function string; use nil outside functions", m.ID)
	}
	if !validPhysicalRange(m.Range) {
		return fmt.Errorf("mutant %s: invalid physical range %+v", m.ID, m.Range)
	}
	if !slices.Contains(mutator.Types, m.Type) {
		return fmt.Errorf("mutant %s: unknown mutation type %d", m.ID, int(m.Type))
	}
	if m.Status < mutator.NotCovered || m.Status > mutator.Equivalent {
		return fmt.Errorf("mutant %s: unknown status %d", m.ID, int(m.Status))
	}

	return nil
}

func buildV1Edit(id string, ed *EditText, includeEdit bool) (*internal.V1Edit, error) {
	if !includeEdit {
		return nil, nil
	}
	if ed == nil {
		return nil, fmt.Errorf("mutant %s: missing edit text", id)
	}
	if !validEditKind(ed.Kind) {
		return nil, fmt.Errorf("mutant %s: invalid edit kind %q", id, ed.Kind)
	}

	return &internal.V1Edit{
		Kind:        ed.Kind,
		Original:    ed.Original,
		Replacement: ed.Replacement,
	}, nil
}

func buildV1Mutant(m Completed, includeEdit bool, seenIDs map[string]bool) (internal.V1Mutant, error) {
	if err := validateV1MutantFields(m, seenIDs); err != nil {
		return internal.V1Mutant{}, err
	}
	elapsedSecs, sel, err := buildV1Execution(m.ID, m.Execution)
	if err != nil {
		return internal.V1Mutant{}, err
	}
	edit, err := buildV1Edit(m.ID, m.Edit, includeEdit)
	if err != nil {
		return internal.V1Mutant{}, err
	}

	var fn *string
	if m.Function != nil {
		name := *m.Function
		fn = &name
	}

	return internal.V1Mutant{
		ID:              m.ID,
		Type:            m.Type.String(),
		File:            m.ModuleFile,
		Function:        fn,
		Status:          m.Status.String(),
		ExecutionMethod: m.Execution.Method,
		ElapsedSeconds:  elapsedSecs,
		TestSelection:   sel,
		Edit:            edit,
		Range: internal.V1Range{
			StartLine:   m.Range.StartLine,
			StartColumn: m.Range.StartColumn,
			StartOffset: m.Range.StartOffset,
			EndLine:     m.Range.EndLine,
			EndColumn:   m.Range.EndColumn,
			EndOffset:   m.Range.EndOffset,
		},
	}, nil
}

func buildV1Execution(id string, exec Execution) (*float64, internal.V1TestSelection, error) {
	pkgs := nonNilStrings(exec.TestSelection.Packages)
	tests := nonNilStrings(exec.TestSelection.Tests)
	mode := exec.TestSelection.Mode

	switch exec.Method {
	case ExecutionNone:
		return buildV1NoneExecution(id, mode, exec.Elapsed, pkgs, tests)
	case ExecutionGoTest, ExecutionSchemata:
		return buildV1RanExecution(id, exec.Method, mode, exec.Elapsed, pkgs, tests)
	default:
		return nil, internal.V1TestSelection{}, fmt.Errorf("mutant %s: unknown execution_method %q", id, exec.Method)
	}
}

func buildV1NoneExecution(
	id, mode string, elapsed *time.Duration, pkgs, tests []string,
) (*float64, internal.V1TestSelection, error) {
	if elapsed != nil {
		return nil, internal.V1TestSelection{}, fmt.Errorf(
			"mutant %s: execution_method none cannot have elapsed time", id,
		)
	}
	if mode != SelectionNotRun && mode != SelectionUnknown {
		return nil, internal.V1TestSelection{}, fmt.Errorf(
			"mutant %s: invalid selection mode %q for execution_method none", id, mode,
		)
	}
	if mode == SelectionNotRun && (len(pkgs) > 0 || len(tests) > 0) {
		return nil, internal.V1TestSelection{}, fmt.Errorf(
			"mutant %s: not_run selection cannot list packages or tests", id,
		)
	}

	return nil, internal.V1TestSelection{Mode: mode, Packages: pkgs, Tests: tests}, nil
}

func buildV1RanExecution(
	id, method, mode string, elapsed *time.Duration, pkgs, tests []string,
) (*float64, internal.V1TestSelection, error) {
	if elapsed == nil {
		return nil, internal.V1TestSelection{}, fmt.Errorf(
			"mutant %s: execution_method %s requires elapsed time", id, method,
		)
	}
	secs := elapsed.Seconds()
	if *elapsed < 0 || math.IsNaN(secs) || math.IsInf(secs, 0) {
		return nil, internal.V1TestSelection{}, fmt.Errorf("mutant %s: invalid elapsed time %v", id, *elapsed)
	}
	if err := validateRanSelectionMode(id, method, mode, pkgs, tests); err != nil {
		return nil, internal.V1TestSelection{}, err
	}

	return &secs, internal.V1TestSelection{Mode: mode, Packages: pkgs, Tests: tests}, nil
}

func validateRanSelectionMode(id, method, mode string, pkgs, tests []string) error {
	switch mode {
	case SelectionSelected:
		if len(pkgs) == 0 || len(tests) == 0 {
			return fmt.Errorf("mutant %s: selected mode requires packages and tests", id)
		}
	case SelectionWholeSuites:
		if len(pkgs) == 0 || len(tests) > 0 {
			return fmt.Errorf("mutant %s: whole_suites mode requires packages and empty tests", id)
		}
	case SelectionUnknown:
	default:
		return fmt.Errorf("mutant %s: invalid selection mode %q for %s", id, mode, method)
	}

	return nil
}

func validMutantID(id string) bool {
	hexPart, ok := strings.CutPrefix(id, mutantIDV1Prefix)
	if !ok || len(hexPart) != sha256HexLen {
		return false
	}
	for i := range len(hexPart) {
		c := hexPart[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}

	return true
}

func validPhysicalRange(r Range) bool {
	if r.StartLine < 1 || r.StartColumn < 1 || r.StartOffset < 0 {
		return false
	}
	if r.EndLine < r.StartLine || r.EndColumn < 1 || r.EndOffset < r.StartOffset {
		return false
	}
	if r.EndLine == r.StartLine && r.EndColumn < r.StartColumn {
		return false
	}

	return true
}

func validEditKind(kind string) bool {
	return kind == EditReplaceToken || kind == EditDoubleNegation || kind == EditAddReturn
}

func isKnownTypeString(s string) bool {
	for _, mt := range mutator.Types {
		if mt.String() == s {
			return true
		}
	}

	return false
}

// nonNilStrings clones s and returns an allocated empty slice when s is empty,
// so encoding/json serializes [] instead of null.
func nonNilStrings(s []string) []string {
	if len(s) == 0 {
		//nolint:revive // enforce-slice-style: encoding/json encodes a nil slice as null, and report-v1.json requires [].
		return make([]string, 0)
	}

	return slices.Clone(s)
}
