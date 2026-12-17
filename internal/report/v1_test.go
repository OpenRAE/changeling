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

package report_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/OpenRAE/go-rae-gremlins/internal/configuration"
	"github.com/OpenRAE/go-rae-gremlins/internal/execution"
	"github.com/OpenRAE/go-rae-gremlins/internal/mutator"
	"github.com/OpenRAE/go-rae-gremlins/internal/report"
	"github.com/OpenRAE/go-rae-gremlins/internal/report/internal"
)

const (
	reportV1SchemaPath = "../../docs/docs/schema/report-v1.json"
	v1TestFile         = "calc.go"
	v1StatePassed      = "passed"
	v1StateNotAssessed = "not_assessed"
	v1ReasonEmpty      = "empty_selection"
	v1ReasonDryRun     = "dry_run"
)

func compileReportV1Schema(t *testing.T) *jsonschema.Schema {
	t.Helper()
	c := jsonschema.NewCompiler()
	schema, err := c.Compile(reportV1SchemaPath)
	if err != nil {
		t.Fatalf("compile %s: %v", reportV1SchemaPath, err)
	}

	return schema
}

func validateAgainstReportV1Schema(t *testing.T, raw []byte) {
	t.Helper()
	payload, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("decode JSON payload: %v", err)
	}
	if err := compileReportV1Schema(t).Validate(payload); err != nil {
		t.Errorf("payload does not conform to %s: %v\npayload:\n%s", reportV1SchemaPath, err, raw)
	}
}

func testMutantID(seed string) string {
	sum := sha256.Sum256([]byte(seed))

	return "gremlins-mutant-v1:" + hex.EncodeToString(sum[:])
}

func strPtr(s string) *string {
	return &s
}

func durPtr(d time.Duration) *time.Duration {
	return &d
}

func noneExecution() report.Execution {
	return report.Execution{
		Method:        report.ExecutionNone,
		TestSelection: report.TestSelection{Mode: report.SelectionNotRun},
	}
}

func sampleCompleted(
	idSeed, modFile string, fn *string, offsets [2]int, mt mutator.Type, st mutator.Status, exec report.Execution,
) report.Completed {
	startOff, endOff := offsets[0], offsets[1]

	return report.Completed{
		ID:               testMutantID(idSeed),
		ModuleFile:       modFile,
		Function:         fn,
		EquivalentReason: "secret reviewer comment that must not leak",
		Source: mutator.Source{
			File:  modFile,
			Text:  []byte("package p\n// confidential source that must not leak\n"),
			Start: startOff,
			End:   endOff,
		},
		Position:    newPosition(modFile, startOff+1, 3),
		EndPosition: newPosition(modFile, endOff+1, 3),
		Range: report.Range{
			StartLine:   3,
			StartColumn: startOff + 1,
			StartOffset: startOff,
			EndLine:     3,
			EndColumn:   endOff + 1,
			EndOffset:   endOff,
		},
		Execution: exec,
		Type:      mt,
		Status:    st,
	}
}

func sampleFunctionForIndex(i int) *string {
	switch i % 3 {
	case 0:
		return strPtr("Compute")
	case 1:
		return strPtr("Cache.Get")
	default:
		return nil
	}
}

func sampleExecutionForStatus(st mutator.Status, i int) report.Execution {
	switch st {
	case mutator.Killed, mutator.NotViable, mutator.TimedOut:
		return report.Execution{
			Method:  report.ExecutionGoTest,
			Elapsed: durPtr(time.Duration(i) * time.Millisecond),
			TestSelection: report.TestSelection{
				Mode:     report.SelectionSelected,
				Packages: []string{"example.com/mod/pkg"},
				Tests:    []string{"example.com/mod/pkg.TestCase"},
			},
		}
	case mutator.Lived, mutator.MemoryError:
		return report.Execution{
			Method:  report.ExecutionSchemata,
			Elapsed: durPtr(0),
			TestSelection: report.TestSelection{
				Mode:     report.SelectionWholeSuites,
				Packages: []string{"example.com/mod/pkg"},
			},
		}
	case mutator.NotCovered, mutator.Runnable, mutator.Skipped, mutator.Equivalent:
		return noneExecution()
	default:
		return noneExecution()
	}
}

func buildAllStatusAndTypeMutants(statuses []mutator.Status) ([]report.Completed, int) {
	count := max(len(statuses), len(mutator.Types))
	mutants := make([]report.Completed, 0, count)
	for i := count - 1; i >= 0; i-- {
		st := statuses[i%len(statuses)]
		mt := mutator.Types[i%len(mutator.Types)]
		fn := sampleFunctionForIndex(i)
		exec := sampleExecutionForStatus(st, i)
		file := fmt.Sprintf("pkg/f%02d.go", i/2)
		startOff := (i % 2) * 10
		m := sampleCompleted(fmt.Sprintf("m-%d", i), file, fn, [2]int{startOff, startOff + 2}, mt, st, exec)
		m.Edit = &report.EditText{Kind: report.EditReplaceToken, Original: ">=", Replacement: ">"}
		mutants = append(mutants, m)
	}

	return mutants, count
}

func assertPhysicalMutantOrder(t *testing.T, mutants []internal.V1Mutant) {
	t.Helper()
	for i := 1; i < len(mutants); i++ {
		prev, cur := mutants[i-1], mutants[i]
		if prev.File > cur.File || (prev.File == cur.File && prev.Range.StartOffset > cur.Range.StartOffset) {
			t.Errorf("mutants[%d] (%s:%d) out of physical order after (%s:%d)",
				i, cur.File, cur.Range.StartOffset, prev.File, prev.Range.StartOffset)
		}
	}
}

func assertOwnerOnlyUnixMode(t *testing.T, output string) {
	t.Helper()
	if os.PathSeparator != '/' {
		return
	}
	info, err := os.Stat(output)
	if err != nil {
		t.Fatalf("stat output: %v", err)
	}
	if mode := info.Mode().Perm(); mode&0o077 != 0 {
		t.Errorf("json-v1 mode = %o, want no group/other access", mode)
	}
}

func TestFeatureJSONV1MatchesSchemaAcrossAllStatusesAndTypes(t *testing.T) {
	mutants, count := buildAllStatusAndTypeMutants(allStatuses())

	output := filepath.Join(t.TempDir(), "report-v1.json")
	isolateConfig(t)
	initSilentLog(t)
	configuration.Set(configuration.UnleashOutputKey, output)
	configuration.Set(configuration.UnleashOutputFormatKey, configuration.OutputFormatJSONV1)

	results := report.Results{
		Module:  "example.com/mod",
		Elapsed: 1500 * time.Millisecond,
		Scope: report.Scope{
			ScanDir:          "pkg",
			IncludeFiles:     []string{"^f"},
			IncludeFunctions: []string{"^Compute$", `^Cache\.Get$`},
			ExcludeFiles:     []string{"_gen\\.go$"},
			MutationTypes:    []string{testArithOp, mutator.ConditionalsBoundary.String()},
			Diff:             "origin/dev",
			Tags:             []string{"integration"},
			CoverPackages:    []string{"./pkg/..."},
			Schemata:         true,
			TestSelection:    true,
		},
		Mutants: mutants,
	}
	if err := report.Do(results); err != nil {
		t.Fatalf("Do() error = %v, want nil", err)
	}

	//nolint:gosec // test reads its temporary output file
	raw, err := os.ReadFile(output)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	validateAgainstReportV1Schema(t, raw)

	for _, forbidden := range []string{"secret reviewer comment", "confidential source", `"edit"`, "equivalent_reason"} {
		if bytes.Contains(raw, []byte(forbidden)) {
			t.Errorf("default json-v1 payload leaked %q:\n%s", forbidden, raw)
		}
	}

	var got internal.V1Report
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("decode V1Report: %v", err)
	}
	if got.Counts.Total != count {
		t.Errorf("counts.total = %d, want %d", got.Counts.Total, count)
	}
	sum := got.Counts.Killed + got.Counts.Lived + got.Counts.NotCovered +
		got.Counts.TimedOut + got.Counts.MemoryError + got.Counts.NotViable +
		got.Counts.Skipped + got.Counts.Equivalent + got.Counts.Runnable
	if sum != got.Counts.Total {
		t.Errorf("sum of status counts = %d, want counts.total %d", sum, got.Counts.Total)
	}
	assertPhysicalMutantOrder(t, got.Mutants)
	assertOwnerOnlyUnixMode(t, output)
}

func TestFeatureJSONV1IncludesEditTextOnlyWhenRequested(t *testing.T) {
	exec := noneExecution()
	m1 := sampleCompleted(
		"tok", v1TestFile, strPtr("F"), [2]int{10, 12},
		mutator.ConditionalsBoundary, mutator.NotCovered, exec,
	)
	m1.Edit = &report.EditText{Kind: report.EditReplaceToken, Original: ">=", Replacement: ">"}
	m2 := sampleCompleted(
		"neg", v1TestFile, strPtr("F"), [2]int{20, 21},
		mutator.InvertLogical, mutator.NotCovered, exec,
	)
	m2.Edit = &report.EditText{Kind: report.EditDoubleNegation, Original: "!", Replacement: "!!"}
	m3 := sampleCompleted(
		"ext", v1TestFile, strPtr("F"), [2]int{0, 27},
		mutator.ExtremeZero, mutator.NotCovered, exec,
	)
	m3.Range = report.Range{
		StartLine: 1, StartColumn: 1, StartOffset: 0,
		EndLine: 3, EndColumn: 2, EndOffset: 27,
	}
	m3.Edit = &report.EditText{
		Kind:        report.EditAddReturn,
		Original:    "func F() int {\n\treturn 2\n}",
		Replacement: "return 0",
	}

	output := filepath.Join(t.TempDir(), "edit.json")
	isolateConfig(t)
	initSilentLog(t)
	configuration.Set(configuration.UnleashOutputKey, output)
	configuration.Set(configuration.UnleashOutputFormatKey, configuration.OutputFormatJSONV1)
	configuration.Set(configuration.UnleashOutputEditTextKey, true)

	if err := report.Do(report.Results{Module: "example.com/edit", Mutants: []report.Completed{m1, m2, m3}}); err != nil {
		t.Fatalf("Do() error = %v, want nil", err)
	}
	//nolint:gosec // test reads its temporary output file
	raw, err := os.ReadFile(output)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	validateAgainstReportV1Schema(t, raw)

	var got internal.V1Report
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("decode V1Report: %v", err)
	}
	wantEdits := []*internal.V1Edit{
		{Kind: "add_return", Original: "func F() int {\n\treturn 2\n}", Replacement: "return 0"},
		{Kind: "replace_token", Original: ">=", Replacement: ">"},
		{Kind: "double_negation", Original: "!", Replacement: "!!"},
	}
	gotEdits := []*internal.V1Edit{got.Mutants[0].Edit, got.Mutants[1].Edit, got.Mutants[2].Edit}
	if diff := cmp.Diff(wantEdits, gotEdits); diff != "" {
		t.Errorf("edits mismatch (-want +got):\n%s", diff)
	}
}

func TestFeatureJSONV1WritesFreshEmptyResultReplacingStaleArtifact(t *testing.T) {
	dir := t.TempDir()
	legacyOut := filepath.Join(dir, "legacy.json")
	v1Out := filepath.Join(dir, "v1.json")
	htmlOut := filepath.Join(dir, "report.html")
	writeFile(t, legacyOut, "stale legacy report")
	writeFile(t, v1Out, "stale v1 report")

	isolateConfig(t)
	initSilentLog(t)
	configuration.Set(configuration.UnleashOutputKey, legacyOut)
	if err := report.Do(report.Results{Module: "example.com/empty"}); err != nil {
		t.Fatalf("legacy empty Do() error = %v, want nil", err)
	}
	//nolint:gosec // test reads its temporary output file
	if data, err := os.ReadFile(legacyOut); err != nil || string(data) != "stale legacy report" {
		t.Fatalf("legacy output = %q, %v, want stale file untouched", data, err)
	}

	isolateConfig(t)
	initSilentLog(t)
	configuration.Set(configuration.UnleashOutputKey, v1Out)
	configuration.Set(configuration.UnleashOutputFormatKey, configuration.OutputFormatJSONV1)
	configuration.Set(configuration.UnleashHTMLReportKey, htmlOut)
	results := report.Results{
		Module: "example.com/empty",
		Scope: report.Scope{
			ScanDir:          "internal/store",
			IncludeFunctions: []string{"^NoMatch$"},
			MutationTypes:    []string{testArithOp},
		},
	}
	if err := report.Do(results); err != nil {
		t.Fatalf("json-v1 empty Do() error = %v, want nil", err)
	}
	if _, err := os.Stat(htmlOut); err == nil {
		t.Errorf("HTML report %q exists on empty run, want no HTML file", htmlOut)
	}

	//nolint:gosec // test reads its temporary output file
	raw, err := os.ReadFile(v1Out)
	if err != nil {
		t.Fatalf("read empty v1 output: %v", err)
	}
	validateAgainstReportV1Schema(t, raw)

	var got internal.V1Report
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("decode empty V1Report: %v", err)
	}
	if got.Assessment.State != v1StateNotAssessed || got.Assessment.Reason != v1ReasonEmpty {
		t.Errorf("assessment = %+v, want not_assessed/empty_selection", got.Assessment)
	}
	if got.Counts != (internal.V1Counts{}) {
		t.Errorf("counts = %+v, want all zeros", got.Counts)
	}
	if got.Mutants == nil || len(got.Mutants) != 0 {
		t.Errorf("mutants = %#v, want non-nil empty slice", got.Mutants)
	}
	if got.Scope.ScanDir != "internal/store" || len(got.Scope.IncludeFunctions) != 1 {
		t.Errorf("scope = %+v, want preserved empty-run scope", got.Scope)
	}
}

type v1AssessmentCase struct {
	name         string
	wantState    string
	wantReason   string
	mutants      []report.Completed
	efficacyTh   float64
	coverageTh   float64
	wantExitCode int
	dryRun       bool
	wantNilEff   bool
	wantNilCov   bool
}

func assertV1AssessmentCase(t *testing.T, tc v1AssessmentCase) {
	t.Helper()
	output := filepath.Join(t.TempDir(), "out.json")
	isolateConfig(t)
	initSilentLog(t)
	configuration.Set(configuration.UnleashOutputKey, output)
	configuration.Set(configuration.UnleashOutputFormatKey, configuration.OutputFormatJSONV1)
	configuration.Set(configuration.UnleashDryRunKey, tc.dryRun)
	configuration.Set(configuration.UnleashThresholdEfficacyKey, tc.efficacyTh)
	configuration.Set(configuration.UnleashThresholdMCoverageKey, tc.coverageTh)

	err := report.Do(report.Results{Module: testModule, Mutants: tc.mutants})
	assertExpectedDoExitCode(t, err, tc.wantExitCode)

	//nolint:gosec // test reads its temporary output file
	raw, readErr := os.ReadFile(output)
	if readErr != nil {
		t.Fatalf("report file missing after Do(): %v", readErr)
	}
	validateAgainstReportV1Schema(t, raw)

	var got internal.V1Report
	if unmarshalErr := json.Unmarshal(raw, &got); unmarshalErr != nil {
		t.Fatalf("decode V1Report: %v", unmarshalErr)
	}
	if got.Assessment.State != tc.wantState || got.Assessment.Reason != tc.wantReason {
		t.Errorf("assessment = %+v, want %s/%s", got.Assessment, tc.wantState, tc.wantReason)
	}
	if (got.Assessment.TestEfficacyPercent == nil) != tc.wantNilEff {
		t.Errorf("test_efficacy_percent = %v, want nil=%t", got.Assessment.TestEfficacyPercent, tc.wantNilEff)
	}
	if (got.Assessment.MutationsCoveragePercent == nil) != tc.wantNilCov {
		t.Errorf("mutations_coverage_percent = %v, want nil=%t", got.Assessment.MutationsCoveragePercent, tc.wantNilCov)
	}
}

func assertExpectedDoExitCode(t *testing.T, err error, wantExitCode int) {
	t.Helper()
	if wantExitCode == 0 {
		if err != nil {
			t.Fatalf("Do() error = %v, want nil", err)
		}

		return
	}
	var exitErr *execution.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != wantExitCode {
		t.Fatalf("Do() error = %v, want ExitError with code %d", err, wantExitCode)
	}
}

func TestFeatureJSONV1AssessmentMatchesThresholdExitCodes(t *testing.T) {
	noneExec := noneExecution()
	ranExec := report.Execution{
		Method:        report.ExecutionGoTest,
		Elapsed:       durPtr(10 * time.Millisecond),
		TestSelection: report.TestSelection{Mode: report.SelectionWholeSuites, Packages: []string{testModule}},
	}

	testCases := []v1AssessmentCase{
		{
			name: "no thresholds configured",
			mutants: []report.Completed{
				sampleCompleted("a", v1TestFile, nil, [2]int{1, 2}, mutator.ArithmeticBase, mutator.Lived, ranExec),
			},
			wantState:  v1StatePassed,
			wantReason: "no_thresholds_configured",
		},
		{
			name: "thresholds met",
			mutants: []report.Completed{
				sampleCompleted("a", v1TestFile, nil, [2]int{1, 2}, mutator.ArithmeticBase, mutator.Killed, ranExec),
			},
			efficacyTh: 80,
			coverageTh: 80,
			wantState:  v1StatePassed,
			wantReason: "thresholds_met",
		},
		{
			name: "efficacy precedence over coverage failure",
			mutants: []report.Completed{
				sampleCompleted("a", v1TestFile, nil, [2]int{1, 2}, mutator.ArithmeticBase, mutator.Lived, ranExec),
				sampleCompleted("b", v1TestFile, nil, [2]int{4, 5}, mutator.ArithmeticBase, mutator.NotCovered, noneExec),
			},
			efficacyTh:   80,
			coverageTh:   80,
			wantState:    "failed",
			wantReason:   "efficacy_below_threshold",
			wantExitCode: 10,
		},
		{
			name: "mutations coverage failure",
			mutants: []report.Completed{
				sampleCompleted("a", v1TestFile, nil, [2]int{1, 2}, mutator.ArithmeticBase, mutator.Killed, ranExec),
				sampleCompleted("b", v1TestFile, nil, [2]int{4, 5}, mutator.ArithmeticBase, mutator.NotCovered, noneExec),
			},
			efficacyTh:   80,
			coverageTh:   80,
			wantState:    "failed",
			wantReason:   "mutations_coverage_below_threshold",
			wantExitCode: 11,
		},
		{
			name: "dry run not assessed",
			mutants: []report.Completed{
				sampleCompleted("a", v1TestFile, nil, [2]int{1, 2}, mutator.ArithmeticBase, mutator.Runnable, noneExec),
			},
			dryRun:     true,
			efficacyTh: 90,
			coverageTh: 90,
			wantState:  v1StateNotAssessed,
			wantReason: v1ReasonDryRun,
			wantNilEff: true,
		},
		{
			name: "only skipped and equivalent not assessed",
			mutants: []report.Completed{
				sampleCompleted("a", v1TestFile, nil, [2]int{1, 2}, mutator.ArithmeticBase, mutator.Skipped, noneExec),
				sampleCompleted("b", v1TestFile, nil, [2]int{4, 5}, mutator.ArithmeticBase, mutator.Equivalent, noneExec),
			},
			efficacyTh: 90,
			coverageTh: 90,
			wantState:  v1StateNotAssessed,
			wantReason: "only_skipped_or_equivalent",
		},
		{
			name:       "empty selection not assessed",
			efficacyTh: 90,
			coverageTh: 90,
			wantState:  v1StateNotAssessed,
			wantReason: v1ReasonEmpty,
			wantNilEff: true,
			wantNilCov: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assertV1AssessmentCase(t, tc)
		})
	}
}

type unsafeDestSetup func(t *testing.T, modRoot string) (out, htmlOut string, mutants []report.Completed)

func TestFeatureJSONV1RejectsUnsafeDestinations(t *testing.T) {
	noneExec := noneExecution()
	validMutant := func() report.Completed {
		return sampleCompleted(
			"ok", "dir/p.go", strPtr("F"), [2]int{10, 12},
			mutator.ArithmeticBase, mutator.NotCovered, noneExec,
		)
	}

	testCases := map[string]unsafeDestSetup{
		"existing go file on empty selection": func(t *testing.T, modRoot string) (string, string, []report.Completed) {
			t.Helper()
			target := filepath.Join(modRoot, "dir", "p.go")
			writeFile(t, target, "package dir\n")

			return target, "", nil
		},
		"existing go.mod on empty selection": func(t *testing.T, modRoot string) (string, string, []report.Completed) {
			t.Helper()
			target := filepath.Join(modRoot, "go.mod")
			writeFile(t, target, "module example.com/m\n")

			return target, "", nil
		},
		"existing go.sum on empty selection": func(t *testing.T, modRoot string) (string, string, []report.Completed) {
			t.Helper()
			target := filepath.Join(modRoot, "go.sum")
			writeFile(t, target, "h1:checksum\n")

			return target, "", nil
		},
		"hard link alias to module go.mod": func(t *testing.T, modRoot string) (string, string, []report.Completed) {
			t.Helper()
			gomod := filepath.Join(modRoot, "go.mod")
			writeFile(t, gomod, "module example.com/m\n")
			alias := filepath.Join(modRoot, "out.json")
			if err := os.Link(gomod, alias); err != nil {
				t.Skipf("hard links unavailable: %v", err)
			}

			return alias, "", nil
		},
		"reported source via ModuleRoot only": func(t *testing.T, modRoot string) (string, string, []report.Completed) {
			t.Helper()
			src := filepath.Join(modRoot, "dir", "p.go")
			writeFile(t, src, "package dir\n")
			m := validMutant()
			m.Source.File = ""

			return src, "", []report.Completed{m}
		},
		"reported physical source file": func(t *testing.T, modRoot string) (string, string, []report.Completed) {
			t.Helper()
			src := filepath.Join(modRoot, "dir", "p.go")
			writeFile(t, src, "package dir\n")

			return src, "", []report.Completed{validMutant()}
		},
		"same path as HTML report on empty": func(t *testing.T, modRoot string) (string, string, []report.Completed) {
			t.Helper()
			same := filepath.Join(modRoot, "same.out")

			return same, same, nil
		},
	}

	for name, setup := range testCases {
		t.Run(name, func(t *testing.T) {
			modRoot := t.TempDir()
			out, htmlOut, mutants := setup(t, modRoot)
			before := readDir(t, modRoot)

			isolateConfig(t)
			initSilentLog(t)
			configuration.Set(configuration.UnleashOutputKey, out)
			configuration.Set(configuration.UnleashOutputFormatKey, configuration.OutputFormatJSONV1)
			configuration.Set(configuration.UnleashHTMLReportKey, htmlOut)

			err := report.Do(report.Results{
				Module:     testModule,
				ModuleRoot: modRoot,
				SourceDir:  modRoot,
				Mutants:    mutants,
			})
			if err == nil {
				t.Fatal("Do() error = nil, want destination error")
			}
			if diff := cmp.Diff(before, readDir(t, modRoot)); diff != "" {
				t.Errorf("directory modified on rejected destination (-before +after):\n%s", diff)
			}
		})
	}
}

func TestFeatureJSONV1RejectsInvalidMetadata(t *testing.T) {
	noneExec := noneExecution()
	validMutant := func() report.Completed {
		return sampleCompleted(
			"ok", "dir/p.go", strPtr("F"), [2]int{10, 12},
			mutator.ArithmeticBase, mutator.NotCovered, noneExec,
		)
	}
	negDur := -time.Second
	testCases := map[string]struct {
		editText bool
		results  func() report.Results
	}{
		"missing module": {
			results: func() report.Results {
				return report.Results{Mutants: []report.Completed{validMutant()}}
			},
		},
		"malformed ID": {
			results: func() report.Results {
				m := validMutant()
				m.ID = "bad-id"

				return report.Results{Module: testModule, Mutants: []report.Completed{m}}
			},
		},
		"duplicate ID": {
			results: func() report.Results {
				m1 := validMutant()
				m2 := validMutant()
				m2.Range.StartOffset = 20
				m2.Range.EndOffset = 22

				return report.Results{Module: testModule, Mutants: []report.Completed{m1, m2}}
			},
		},
		"escaping module file": {
			results: func() report.Results {
				m := validMutant()
				m.ModuleFile = "../escape.go"

				return report.Results{Module: testModule, Mutants: []report.Completed{m}}
			},
		},
		"escaping scan dir": {
			results: func() report.Results {
				return report.Results{
					Module: testModule,
					Scope:  report.Scope{ScanDir: "../outside"},
				}
			},
		},
		"unknown mutation type in scope": {
			results: func() report.Results {
				return report.Results{
					Module: testModule,
					Scope:  report.Scope{MutationTypes: []string{"NOT_A_MUTATION"}},
				}
			},
		},
		"zero start line in physical range": {
			results: func() report.Results {
				m := validMutant()
				m.Range.StartLine = 0

				return report.Results{Module: testModule, Mutants: []report.Completed{m}}
			},
		},
		"end column before start column on same line": {
			results: func() report.Results {
				m := validMutant()
				m.Range = report.Range{
					StartLine: 2, StartColumn: 10, StartOffset: 20,
					EndLine: 2, EndColumn: 9, EndOffset: 21,
				}

				return report.Results{Module: testModule, Mutants: []report.Completed{m}}
			},
		},
		"none execution with selected mode": {
			results: func() report.Results {
				m := validMutant()
				m.Execution.TestSelection.Mode = report.SelectionSelected

				return report.Results{Module: testModule, Mutants: []report.Completed{m}}
			},
		},
		"none execution with not_run packages": {
			results: func() report.Results {
				m := validMutant()
				m.Execution.TestSelection.Packages = []string{testModule}

				return report.Results{Module: testModule, Mutants: []report.Completed{m}}
			},
		},
		"end offset before start offset": {
			results: func() report.Results {
				m := validMutant()
				m.Range.StartOffset = 15
				m.Range.EndOffset = 10

				return report.Results{Module: testModule, Mutants: []report.Completed{m}}
			},
		},
		"none execution with elapsed duration": {
			results: func() report.Results {
				m := validMutant()
				m.Execution.Elapsed = durPtr(time.Millisecond)

				return report.Results{Module: testModule, Mutants: []report.Completed{m}}
			},
		},
		"go_test execution without elapsed duration": {
			results: func() report.Results {
				m := validMutant()
				m.Execution = report.Execution{
					Method:        report.ExecutionGoTest,
					TestSelection: report.TestSelection{Mode: report.SelectionWholeSuites, Packages: []string{testModule}},
				}

				return report.Results{Module: testModule, Mutants: []report.Completed{m}}
			},
		},
		"negative elapsed duration": {
			results: func() report.Results {
				m := validMutant()
				m.Execution = report.Execution{
					Method:        report.ExecutionGoTest,
					Elapsed:       &negDur,
					TestSelection: report.TestSelection{Mode: report.SelectionWholeSuites, Packages: []string{testModule}},
				}

				return report.Results{Module: testModule, Mutants: []report.Completed{m}}
			},
		},
		"missing edit text when requested": {
			editText: true,
			results: func() report.Results {
				return report.Results{Module: testModule, Mutants: []report.Completed{validMutant()}}
			},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			out := filepath.Join(t.TempDir(), "invalid.json")
			isolateConfig(t)
			initSilentLog(t)
			configuration.Set(configuration.UnleashOutputKey, out)
			configuration.Set(configuration.UnleashOutputFormatKey, configuration.OutputFormatJSONV1)
			configuration.Set(configuration.UnleashOutputEditTextKey, tc.editText)

			if err := report.Do(tc.results()); err == nil {
				t.Fatal("Do() error = nil, want validation error")
			}
			if _, statErr := os.Stat(out); statErr == nil {
				t.Errorf("output file %q was created for invalid metadata", out)
			}
		})
	}
}

func decodeJSONMap(t *testing.T, raw string) map[string]any {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal([]byte(raw), &doc); err != nil {
		t.Fatalf("unmarshal test map: %v", err)
	}

	return doc
}

func TestFeatureReportV1SchemaRejectsInvalidPayloads(t *testing.T) {
	schema := compileReportV1Schema(t)
	const validEmptyJSON = `{"schema_version":1,"go_module":"example.com/m","elapsed_seconds":0.1,` +
		`"scope":{"scan_dir":".","include_files":[],"include_functions":[],"exclude_files":[],` +
		`"mutation_types":["ARITHMETIC_BASE"],"diff":"","tags":[],"cover_packages":[],` +
		`"dry_run":false,"descartes":false,"integration":false,"schemata":false,` +
		`"test_selection":false,"cross_package":false},` +
		`"assessment":{"state":"not_assessed","reason":"empty_selection",` +
		`"test_efficacy_percent":null,"mutations_coverage_percent":null,` +
		`"thresholds":{"efficacy_percent":0,"mutations_coverage_percent":0}},` +
		`"counts":{"total":0,"killed":0,"lived":0,"not_covered":0,"timed_out":0,` +
		`"memory_error":0,"not_viable":0,"skipped":0,"equivalent":0,"runnable":0},"mutants":[]}`
	base := func() map[string]any {
		return decodeJSONMap(t, validEmptyJSON)
	}

	if err := schema.Validate(base()); err != nil {
		t.Fatalf("base empty payload failed schema validation: %v", err)
	}

	invalid := map[string]func(doc map[string]any){
		"wrong schema version": func(doc map[string]any) {
			doc["schema_version"] = 2
		},
		"unexpected top-level field": func(doc map[string]any) {
			doc["source"] = "package p"
		},
		"passed state with dry_run reason": func(doc map[string]any) {
			a, ok := doc["assessment"].(map[string]any)
			if !ok {
				t.Fatal("assessment is not a map")
			}
			a["state"] = v1StatePassed
			a["reason"] = v1ReasonDryRun
		},
		"null mutants array": func(doc map[string]any) {
			doc["mutants"] = nil
		},
		"mutant with free-text equivalent_reason": func(doc map[string]any) {
			m := decodeJSONMap(t, fmt.Sprintf(
				`{"id":%q,"type":%q,"file":"calc.go","function":null,`+
					`"range":{"start_line":1,"start_column":1,"start_offset":0,"end_line":1,"end_column":2,"end_offset":1},`+
					`"status":"EQUIVALENT","execution_method":"none","elapsed_seconds":null,`+
					`"test_selection":{"mode":"not_run","packages":[],"tests":[]},"equivalent_reason":"forbidden prose"}`,
				testMutantID("x"), testArithOp,
			))
			doc["mutants"] = []any{m}
		},
		"go_test execution with null elapsed_seconds": func(doc map[string]any) {
			m := decodeJSONMap(t, fmt.Sprintf(
				`{"id":%q,"type":%q,"file":"calc.go","function":"F",`+
					`"range":{"start_line":1,"start_column":1,"start_offset":0,"end_line":1,"end_column":2,"end_offset":1},`+
					`"status":"KILLED","execution_method":"go_test","elapsed_seconds":null,`+
					`"test_selection":{"mode":"whole_suites","packages":[%q],"tests":[]}}`,
				testMutantID("y"), testArithOp, testModule,
			))
			doc["mutants"] = []any{m}
		},
	}

	for name, mutate := range invalid {
		t.Run(name, func(t *testing.T) {
			doc := base()
			mutate(doc)
			raw, err := json.Marshal(doc)
			if err != nil {
				t.Fatalf("marshal doc: %v", err)
			}
			decoded, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
			if err != nil {
				t.Fatalf("decode doc: %v", err)
			}
			if err := schema.Validate(decoded); err == nil {
				t.Errorf("schema accepted invalid payload %q", name)
			}
		})
	}
}

func extractReferenceJSONBlock(t *testing.T, page, heading string) []byte {
	t.Helper()
	_, after, ok := strings.Cut(page, "\n"+heading+"\n")
	if !ok {
		t.Fatalf("unleash reference has no heading %q", heading)
	}
	_, block, ok := strings.Cut(after, "```json\n")
	if !ok {
		t.Fatalf("heading %q has no json code block", heading)
	}
	body, _, ok := strings.Cut(block, "\n```")
	if !ok {
		t.Fatalf("heading %q json code block has no closing fence", heading)
	}

	return []byte(body)
}

func TestFeatureUnleashReferenceJSONV1ExamplesMatchSchema(t *testing.T) {
	const unleashPagePath = "../../docs/docs/usage/commands/unleash/index.md"
	rawPage, err := os.ReadFile(unleashPagePath)
	if err != nil {
		t.Fatalf("read %s: %v", unleashPagePath, err)
	}
	page := strings.ReplaceAll(string(rawPage), "\r\n", "\n")

	populated := extractReferenceJSONBlock(t, page, "#### Populated json-v1 example")
	validateAgainstReportV1Schema(t, populated)
	var popDoc internal.V1Report
	if err := json.Unmarshal(populated, &popDoc); err != nil {
		t.Fatalf("decode populated example: %v", err)
	}
	if len(popDoc.Mutants) == 0 || popDoc.Counts.Total != len(popDoc.Mutants) {
		t.Errorf("populated example counts.total=%d mutants=%d, want non-empty matching counts",
			popDoc.Counts.Total, len(popDoc.Mutants))
	}

	empty := extractReferenceJSONBlock(t, page, "#### Empty json-v1 example")
	validateAgainstReportV1Schema(t, empty)
	var emptyDoc internal.V1Report
	if err := json.Unmarshal(empty, &emptyDoc); err != nil {
		t.Fatalf("decode empty example: %v", err)
	}
	if len(emptyDoc.Mutants) != 0 || emptyDoc.Counts.Total != 0 || emptyDoc.Assessment.Reason != v1ReasonEmpty {
		t.Errorf("empty example = %+v, want zero mutants and empty_selection", emptyDoc)
	}
}
