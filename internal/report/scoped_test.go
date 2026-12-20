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
	"encoding/json"
	"errors"
	"fmt"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/OpenRAE/changeling/internal/configuration"
	"github.com/OpenRAE/changeling/internal/execution"
	"github.com/OpenRAE/changeling/internal/mutator"
	"github.com/OpenRAE/changeling/internal/report"
	"github.com/OpenRAE/changeling/internal/report/internal"
)

func scopedMutant(
	idx int, modFile, displayFile string, fn *string, st mutator.Status,
) report.Completed {
	c := sampleCompleted(
		fmt.Sprintf("scoped-%d", idx),
		modFile,
		fn,
		[2]int{idx * 2, idx*2 + 1},
		mutator.ArithmeticBase,
		st,
		sampleExecutionForStatus(st, idx),
	)
	if displayFile != "" {
		c.Position = token.Position{Filename: displayFile, Line: idx + 1, Column: 1}
	}

	return c
}

func scopedResults(module, scanDir string, mutants []report.Completed) report.Results {
	return report.Results{
		Module:    module,
		SourceDir: scanDir,
		Mutants:   mutants,
		Elapsed:   time.Second,
		Scope: report.Scope{
			ScanDir:       scanDir,
			MutationTypes: []string{mutator.ArithmeticBase.String()},
		},
	}
}

type scopedTestCase struct {
	name        string
	settings    map[string]any
	scanDir     string
	mutants     []report.Completed
	wantExit    int
	wantErrSubs []string
	wantOutSubs []string
}

func runScopedTestCases(t *testing.T, testCases []scopedTestCase) {
	t.Helper()
	const mod = "example.com/app"
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			out, _ := resetLimitTest(t)
			for k, v := range tc.settings {
				configuration.Set(k, v)
			}

			err := report.Do(scopedResults(mod, tc.scanDir, tc.mutants))
			assertExitCode(t, err, tc.wantExit)
			if err != nil {
				for _, sub := range tc.wantErrSubs {
					if !strings.Contains(err.Error(), sub) {
						t.Errorf("error = %q, want substring %q", err.Error(), sub)
					}
				}
			}
			for _, sub := range tc.wantOutSubs {
				if !strings.Contains(out.String(), sub) {
					t.Errorf("stdout = %q, want substring %q", out.String(), sub)
				}
			}
		})
	}
}

func TestFeatureScopedThresholdsMatchingAndScores(t *testing.T) {
	runScopedTestCases(t, []scopedTestCase{
		{
			name: "high overall score hides failing critical function",
			settings: map[string]any{
				configuration.UnleashThresholdEfficacyKey: 80.0,
				configuration.UnleashThresholdScopesKey: []string{
					"example.com/app/payments#Authorize=efficacy:90",
				},
			},
			scanDir: ".",
			mutants: []report.Completed{
				scopedMutant(1, "other/a.go", "", strPtr("Helper"), mutator.Killed),
				scopedMutant(2, "other/a.go", "", strPtr("Helper"), mutator.Killed),
				scopedMutant(3, "other/a.go", "", strPtr("Helper"), mutator.Killed),
				scopedMutant(4, "other/a.go", "", strPtr("Helper"), mutator.Killed),
				scopedMutant(5, "other/a.go", "", strPtr("Helper"), mutator.Killed),
				scopedMutant(6, "other/a.go", "", strPtr("Helper"), mutator.Killed),
				scopedMutant(7, "other/a.go", "", strPtr("Helper"), mutator.Killed),
				scopedMutant(8, "other/a.go", "", strPtr("Helper"), mutator.Killed),
				scopedMutant(9, "other/a.go", "", strPtr("Helper"), mutator.Killed),
				scopedMutant(10, "payments/auth.go", "", strPtr("Authorize"), mutator.Lived),
			},
			wantExit: 10,
			wantErrSubs: []string{
				`"example.com/app/payments#Authorize"`,
				"efficacy",
				"0.00%",
				"90.00%",
				"matching: 1",
				"assessed: 1",
			},
			wantOutSubs: []string{
				"Test efficacy: 90.00%",
				"Scoped thresholds:",
				`"example.com/app/payments#Authorize"`,
				"FAILED",
			},
		},
		{
			name: "exact package match ignores prefix sibling and subpackage",
			settings: map[string]any{
				configuration.UnleashThresholdScopesKey: []string{
					"example.com/app/pay=efficacy:80",
				},
			},
			scanDir: ".",
			mutants: []report.Completed{
				scopedMutant(1, "pay/a.go", "", strPtr("Run"), mutator.Killed),
				scopedMutant(2, "payments/a.go", "", strPtr("Run"), mutator.Lived),
				scopedMutant(3, "pay/sub/a.go", "", strPtr("Run"), mutator.Lived),
			},
			wantExit: 0,
			wantOutSubs: []string{
				`"example.com/app/pay" efficacy: PASSED 100.00% (min: 80.00%, matching: 1, assessed: 1)`,
			},
		},
		{
			name: "root package and subdirectory scan use module-relative ModuleFile not display name",
			settings: map[string]any{
				configuration.UnleashThresholdScopesKey: []string{
					"example.com/app=efficacy:100",
					"example.com/app/payments=mutant-coverage:50",
				},
			},
			scanDir: "payments",
			mutants: []report.Completed{
				scopedMutant(1, "root.go", "fake.go", strPtr("Main"), mutator.Killed),
				scopedMutant(2, "payments/auth.go", "//line/bogus/path.go", strPtr("Check"), mutator.Killed),
				scopedMutant(3, "payments/auth.go", "auth.go", strPtr("Check"), mutator.NotCovered),
			},
			wantExit: 0,
			wantOutSubs: []string{
				`"example.com/app" efficacy: PASSED 100.00%`,
				`"example.com/app/payments" mutant-coverage: PASSED 50.00%`,
			},
		},
		{
			name: "overlapping scopes, methods, init, and package initializer",
			settings: map[string]any{
				configuration.UnleashThresholdScopesKey: []string{
					"example.com/app/payments=efficacy:50",
					"example.com/app/payments#Box.Check=efficacy:100",
					"example.com/app/payments#init=mutant-coverage:100",
					"example.com/app/billing#Check=efficacy:100",
				},
			},
			scanDir: ".",
			mutants: []report.Completed{
				scopedMutant(1, "payments/a.go", "", strPtr("Box.Check"), mutator.Killed),
				scopedMutant(2, "payments/a.go", "", strPtr("init"), mutator.Lived),
				scopedMutant(3, "payments/a.go", "", nil, mutator.Lived),
				scopedMutant(4, "billing/b.go", "", strPtr("Check"), mutator.Killed),
				scopedMutant(5, "payments/a.go", "", strPtr("Box.Check"), mutator.Killed),
			},
			wantExit: 0,
			wantOutSubs: []string{
				`"example.com/app/payments" efficacy: PASSED 50.00% (min: 50.00%, matching: 4, assessed: 4)`,
				`"example.com/app/payments#Box.Check" efficacy: PASSED 100.00% (min: 100.00%, matching: 2, assessed: 2)`,
				`"example.com/app/payments#init" mutant-coverage: PASSED 100.00% (min: 100.00%, matching: 1, assessed: 1)`,
				`"example.com/app/billing#Check" efficacy: PASSED 100.00% (min: 100.00%, matching: 1, assessed: 1)`,
			},
		},
		{
			name: "unrounded near-boundary failure preserves precision",
			settings: map[string]any{
				configuration.UnleashThresholdScopesKey: []string{
					"example.com/app/p=efficacy:66.67",
				},
			},
			scanDir: ".",
			mutants: []report.Completed{
				scopedMutant(1, "p/a.go", "", strPtr("F"), mutator.Killed),
				scopedMutant(2, "p/a.go", "", strPtr("F"), mutator.Killed),
				scopedMutant(3, "p/a.go", "", strPtr("F"), mutator.Lived),
			},
			wantExit: 10,
			wantErrSubs: []string{
				`"example.com/app/p"`,
				"66.6666",
				"66.67%",
			},
		},
	})
}

func TestFeatureScopedThresholdsStatesAndPrecedence(t *testing.T) {
	runScopedTestCases(t, []scopedTestCase{
		{
			name: "uncovered-only and inconclusive-only scopes fail active thresholds",
			settings: map[string]any{
				configuration.UnleashThresholdScopesKey: []string{
					"example.com/app/u=mutant-coverage:1",
					"example.com/app/t=efficacy:1",
				},
			},
			scanDir: ".",
			mutants: []report.Completed{
				scopedMutant(1, "u/a.go", "", strPtr("F"), mutator.NotCovered),
				scopedMutant(2, "t/a.go", "", strPtr("F"), mutator.TimedOut),
			},
			wantExit: 10,
			wantErrSubs: []string{
				`"example.com/app/t" efficacy`,
				`"example.com/app/u" mutant-coverage`,
			},
		},
		{
			name: "skipped and equivalent only bypasses scoped percentage",
			settings: map[string]any{
				configuration.UnleashThresholdScopesKey: []string{
					"example.com/app/s=efficacy:90",
					"example.com/app/s=mutant-coverage:90",
				},
			},
			scanDir: ".",
			mutants: []report.Completed{
				scopedMutant(1, "s/a.go", "", strPtr("F"), mutator.Skipped),
				scopedMutant(2, "s/a.go", "", strPtr("F"), mutator.Equivalent),
			},
			wantExit: 0,
			wantOutSubs: []string{
				`"example.com/app/s" efficacy: not assessed (only skipped or equivalent`,
				`"example.com/app/s" mutant-coverage: not assessed (only skipped or equivalent`,
			},
		},
		{
			name: "active missing scope fails with metric exit code on non-empty run",
			settings: map[string]any{
				configuration.UnleashThresholdScopesKey: []string{
					"example.com/app/missing#Fn=mutant-coverage:80",
				},
			},
			scanDir: ".",
			mutants: []report.Completed{
				scopedMutant(1, "other/a.go", "", strPtr("F"), mutator.Killed),
			},
			wantExit: 11,
			wantErrSubs: []string{
				`"example.com/app/missing#Fn"`,
				"mutant-coverage",
				"no matching mutants",
				"80.00%",
			},
			wantOutSubs: []string{
				"FAILED no matching mutants",
			},
		},
		{
			name: "active missing scope fails on empty run",
			settings: map[string]any{
				configuration.UnleashThresholdScopesKey: []string{
					"example.com/app/missing=efficacy:50",
				},
			},
			scanDir:  ".",
			mutants:  nil,
			wantExit: 10,
			wantErrSubs: []string{
				`"example.com/app/missing"`,
				"no matching mutants",
			},
			wantOutSubs: []string{
				"Scoped thresholds:",
				"FAILED no matching mutants",
			},
		},
		{
			name: "disabled rule reports disabled and never fails on missing match",
			settings: map[string]any{
				configuration.UnleashThresholdScopesKey: []string{
					"example.com/app/missing=efficacy:0",
				},
			},
			scanDir:  ".",
			mutants:  nil,
			wantExit: 0,
			wantOutSubs: []string{
				`"example.com/app/missing" efficacy: disabled (matching: 0, assessed: 0)`,
			},
		},
		{
			name: "dry run reports runnable coverage and missing matches without failing",
			settings: map[string]any{
				configuration.UnleashDryRunKey: true,
				configuration.UnleashThresholdScopesKey: []string{
					"example.com/app/p=mutant-coverage:90",
					"example.com/app/p=efficacy:90",
					"example.com/app/missing=mutant-coverage:90",
				},
			},
			scanDir: ".",
			mutants: []report.Completed{
				scopedMutant(1, "p/a.go", "", strPtr("F"), mutator.Runnable),
				scopedMutant(2, "p/a.go", "", strPtr("F"), mutator.NotCovered),
			},
			wantExit: 0,
			wantOutSubs: []string{
				`"example.com/app/p" mutant-coverage: dry run, 50.00%`,
				`"example.com/app/p" efficacy: dry run, not assessed`,
				`"example.com/app/missing" mutant-coverage: dry run, no matching mutants`,
			},
		},
		{
			name: "precedence 10 over 11 over 12 regardless of rule order with all diagnostics",
			settings: map[string]any{
				configuration.UnleashThresholdMCoverageKey:   90.0,
				configuration.UnleashThresholdMaxTimeoutsKey: 0,
				configuration.UnleashThresholdScopesKey: []string{
					"example.com/app/c=mutant-coverage:90",
					"example.com/app/e=efficacy:90",
				},
			},
			scanDir: ".",
			mutants: []report.Completed{
				scopedMutant(1, "c/a.go", "", strPtr("F"), mutator.NotCovered),
				scopedMutant(2, "e/a.go", "", strPtr("F"), mutator.Lived),
				scopedMutant(3, "e/a.go", "", strPtr("F"), mutator.TimedOut),
			},
			wantExit: 10,
			wantErrSubs: []string{
				"overall mutant-coverage below threshold",
				`"example.com/app/c"`,
				`"example.com/app/e"`,
				"max-timeouts exceeded: 1 > 0",
			},
		},
	})
}

func TestFeatureScopedThresholdsBoundariesAndCompatibility(t *testing.T) {
	t.Run("silent mode and output status filter keep all scoped failures", func(t *testing.T) {
		out, _ := resetLimitTest(t)
		configuration.Set(configuration.ChangelingSilentKey, true)
		configuration.Set(configuration.UnleashOutputStatusesKey, "k")
		configuration.Set(configuration.UnleashThresholdScopesKey, []string{
			"example.com/app/p#F=efficacy:100",
		})

		err := report.Do(scopedResults("example.com/app", ".", []report.Completed{
			scopedMutant(1, "p/a.go", "", strPtr("F"), mutator.Lived),
		}))
		assertExitCode(t, err, 10)
		if out.Len() != 0 {
			t.Errorf("silent stdout = %q, want empty", out.String())
		}
		if !strings.Contains(err.Error(), `"example.com/app/p#F"`) {
			t.Errorf("error = %q, want scoped failure", err.Error())
		}
	})

	t.Run("json-v1 stays valid and overall passed while scoped rule fails", func(t *testing.T) {
		resetLimitTest(t)
		outPath := filepath.Join(t.TempDir(), "report.json")
		configuration.Set(configuration.UnleashOutputKey, outPath)
		configuration.Set(configuration.UnleashOutputFormatKey, configuration.OutputFormatJSONV1)
		configuration.Set(configuration.UnleashThresholdEfficacyKey, 50.0)
		configuration.Set(configuration.UnleashThresholdScopesKey, []string{
			"example.com/app/payments#Authorize=efficacy:90",
		})

		err := report.Do(scopedResults("example.com/app", ".", []report.Completed{
			scopedMutant(1, "other/a.go", "", strPtr("Helper"), mutator.Killed),
			scopedMutant(2, "payments/auth.go", "", strPtr("Authorize"), mutator.Lived),
		}))
		assertExitCode(t, err, 10)

		//nolint:gosec // Test reads its own temporary report file.
		raw, readErr := os.ReadFile(outPath)
		if readErr != nil {
			t.Fatalf("read %s: %v", outPath, readErr)
		}
		validateAgainstReportV1Schema(t, raw)

		var payload internal.V1Report
		if err := json.Unmarshal(raw, &payload); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if payload.Assessment.State != v1StatePassed {
			t.Errorf("assessment.state = %q, want %q", payload.Assessment.State, v1StatePassed)
		}
	})

	t.Run("empty json-v1 report is written before scoped missing-match error", func(t *testing.T) {
		resetLimitTest(t)
		outPath := filepath.Join(t.TempDir(), "empty.json")
		configuration.Set(configuration.UnleashOutputKey, outPath)
		configuration.Set(configuration.UnleashOutputFormatKey, configuration.OutputFormatJSONV1)
		configuration.Set(configuration.UnleashThresholdScopesKey, []string{
			"example.com/app/missing=mutant-coverage:50",
		})

		err := report.Do(scopedResults("example.com/app", ".", nil))
		assertExitCode(t, err, 11)

		//nolint:gosec // Test reads its own temporary report file.
		raw, readErr := os.ReadFile(outPath)
		if readErr != nil {
			t.Fatalf("read %s: %v", outPath, readErr)
		}
		validateAgainstReportV1Schema(t, raw)
	})

	t.Run("invalid metadata returns ordinary error exit 1 when active rule exists", func(t *testing.T) {
		cases := []struct {
			name   string
			module string
			mutant report.Completed
		}{
			{
				name:   "empty module",
				module: "",
				mutant: scopedMutant(1, "p/a.go", "", strPtr("F"), mutator.Killed),
			},
			{
				name:   "invalid module file",
				module: "example.com/app",
				mutant: scopedMutant(1, "../escape.go", "", strPtr("F"), mutator.Killed),
			},
			{
				name:   "empty function pointer",
				module: "example.com/app",
				mutant: scopedMutant(1, "p/a.go", "", strPtr(""), mutator.Killed),
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				resetLimitTest(t)
				configuration.Set(configuration.UnleashThresholdScopesKey, []string{
					"example.com/app/p=efficacy:80",
				})
				err := report.Do(scopedResults(tc.module, ".", []report.Completed{tc.mutant}))
				if err == nil {
					t.Fatal("report.Do() error = nil, want ordinary error")
				}
				var exitErr *execution.ExitError
				if errors.As(err, &exitErr) {
					t.Fatalf("got ExitError(%d), want ordinary error: %v", exitErr.ExitCode(), err)
				}
			})
		}
	})

	t.Run("write error takes precedence over scoped threshold exit code", func(t *testing.T) {
		resetLimitTest(t)
		dirPath := t.TempDir()
		configuration.Set(configuration.UnleashOutputKey, dirPath)
		configuration.Set(configuration.UnleashOutputFormatKey, configuration.OutputFormatJSONV1)
		configuration.Set(configuration.UnleashThresholdScopesKey, []string{
			"example.com/app/missing=efficacy:80",
		})

		err := report.Do(scopedResults("example.com/app", ".", nil))
		if err == nil {
			t.Fatal("report.Do() error = nil, want write error")
		}
		var exitErr *execution.ExitError
		if errors.As(err, &exitErr) {
			t.Fatalf("got ExitError(%d), want write error: %v", exitErr.ExitCode(), err)
		}
	})

	t.Run("invalid scoped rule in report.Do returns ordinary error", func(t *testing.T) {
		resetLimitTest(t)
		configuration.Set(configuration.UnleashThresholdScopesKey, []string{"not-a-rule"})

		err := report.Do(scopedResults("example.com/app", ".", nil))
		if err == nil {
			t.Fatal("report.Do() error = nil, want ordinary error")
		}
		var exitErr *execution.ExitError
		if errors.As(err, &exitErr) {
			t.Fatalf("got ExitError(%d), want ordinary error: %v", exitErr.ExitCode(), err)
		}
	})
}
