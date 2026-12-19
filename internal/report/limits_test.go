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
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/OpenRAE/changeling/internal/configuration"
	"github.com/OpenRAE/changeling/internal/execution"
	"github.com/OpenRAE/changeling/internal/log"
	"github.com/OpenRAE/changeling/internal/mutator"
	"github.com/OpenRAE/changeling/internal/report"
	"github.com/OpenRAE/changeling/internal/report/internal"
)

const (
	noAssessedMsg        = "No mutants were assessed (KILLED + LIVED: 0)."
	minAssessedZeroOfOne = "min-assessed not met: 0 < 1"
)

func resetLimitTest(t *testing.T) (*bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	configuration.Reset()
	t.Cleanup(configuration.Reset)
	log.Reset()
	t.Cleanup(log.Reset)
	var out, errOut bytes.Buffer
	log.Init(&out, &errOut)

	return &out, &errOut
}

func makeStatusMutants(counts map[mutator.Status]int) []report.Completed {
	var out []report.Completed
	idx := 0
	order := []mutator.Status{
		mutator.Killed,
		mutator.Lived,
		mutator.NotCovered,
		mutator.TimedOut,
		mutator.MemoryError,
		mutator.NotViable,
		mutator.Skipped,
		mutator.Equivalent,
		mutator.Runnable,
	}
	for _, st := range order {
		for range counts[st] {
			idx++
			out = append(out, sampleCompleted(
				"limit-"+st.String()+"-"+string(rune('0'+idx%10))+"-"+time.Duration(idx).String(),
				v1TestFile,
				strPtr("Compute"),
				[2]int{idx * 2, idx*2 + 1},
				mutator.ArithmeticBase,
				st,
				sampleExecutionForStatus(st, idx),
			))
		}
	}

	return out
}

func runLimitResults(mutants []report.Completed) report.Results {
	return report.Results{
		Module:  "example.com/limits",
		Mutants: mutants,
		Elapsed: time.Second,
		Scope: report.Scope{
			ScanDir:       ".",
			MutationTypes: []string{mutator.ArithmeticBase.String()},
		},
	}
}

func assertExitCode(t *testing.T, err error, want int) {
	t.Helper()
	if want == 0 {
		if err != nil {
			t.Fatalf("report.Do() error = %v, want nil", err)
		}

		return
	}
	if err == nil {
		t.Fatalf("report.Do() error = nil, want exit code %d", want)
	}
	var exitErr *execution.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("report.Do() error = %v (%T), want *execution.ExitError", err, err)
	}
	if exitErr.ExitCode() != want {
		t.Errorf("exit code = %d, want %d (err = %v)", exitErr.ExitCode(), want, err)
	}
}

func TestFeatureResultLimits(t *testing.T) {
	testCases := []struct {
		name       string
		settings   map[string]any
		counts     map[mutator.Status]int
		wantExit   int
		wantSubstr []string
		wantInfo   string
	}{
		{
			name: "10 killed 90 timeouts passes with defaults",
			counts: map[mutator.Status]int{
				mutator.Killed:   10,
				mutator.TimedOut: 90,
			},
			wantExit: 0,
			wantInfo: "Test efficacy: 100.00%",
		},
		{
			name: "10 killed 90 timeouts fails max-timeouts",
			settings: map[string]any{
				configuration.UnleashThresholdMaxTimeoutsKey: 5,
			},
			counts: map[mutator.Status]int{
				mutator.Killed:   10,
				mutator.TimedOut: 90,
			},
			wantExit:   12,
			wantSubstr: []string{"max-timeouts exceeded: 90 > 5"},
			wantInfo:   "Test efficacy: 100.00%",
		},
		{
			name: "explicit max-timeouts zero fails on one timeout",
			settings: map[string]any{
				configuration.UnleashThresholdMaxTimeoutsKey: 0,
			},
			counts: map[mutator.Status]int{
				mutator.Killed:   1,
				mutator.TimedOut: 1,
			},
			wantExit:   12,
			wantSubstr: []string{"max-timeouts exceeded: 1 > 0"},
		},
		{
			name: "explicit max zero passes when count is zero",
			settings: map[string]any{
				configuration.UnleashThresholdMaxTimeoutsKey:     0,
				configuration.UnleashThresholdMaxMemoryErrorsKey: 0,
				configuration.UnleashThresholdMaxNotViableKey:    0,
			},
			counts: map[mutator.Status]int{
				mutator.Killed: 2,
			},
			wantExit: 0,
		},
		{
			name: "equality passes for all limits",
			settings: map[string]any{
				configuration.UnleashThresholdMaxTimeoutsKey:     2,
				configuration.UnleashThresholdMaxMemoryErrorsKey: 1,
				configuration.UnleashThresholdMaxNotViableKey:    3,
				configuration.UnleashThresholdMinAssessedKey:     5,
			},
			counts: map[mutator.Status]int{
				mutator.Killed:      3,
				mutator.Lived:       2,
				mutator.TimedOut:    2,
				mutator.MemoryError: 1,
				mutator.NotViable:   3,
			},
			wantExit: 0,
		},
		{
			name: "reports every failed limit in order",
			settings: map[string]any{
				configuration.UnleashThresholdMaxTimeoutsKey:     0,
				configuration.UnleashThresholdMaxMemoryErrorsKey: 0,
				configuration.UnleashThresholdMaxNotViableKey:    0,
				configuration.UnleashThresholdMinAssessedKey:     5,
			},
			counts: map[mutator.Status]int{
				mutator.Killed:      1,
				mutator.Lived:       1,
				mutator.TimedOut:    2,
				mutator.MemoryError: 3,
				mutator.NotViable:   4,
			},
			wantExit: 12,
			wantSubstr: []string{
				"max-timeouts exceeded: 2 > 0; max-memory-errors exceeded: 3 > 0; " +
					"max-not-viable exceeded: 4 > 0; min-assessed not met: 2 < 5",
			},
		},
		{
			name: "empty selection fails min-assessed and reports no assessment",
			settings: map[string]any{
				configuration.UnleashThresholdMinAssessedKey: 1,
			},
			counts:     nil,
			wantExit:   12,
			wantSubstr: []string{minAssessedZeroOfOne},
			wantInfo:   noAssessedMsg,
		},
		{
			name: "empty dry run bypasses all gates",
			settings: map[string]any{
				configuration.UnleashDryRunKey:               true,
				configuration.UnleashThresholdMinAssessedKey: 10,
				configuration.UnleashThresholdEfficacyKey:    90.0,
			},
			counts:   nil,
			wantExit: 0,
		},
		{
			name: "non-empty dry run bypasses all gates",
			settings: map[string]any{
				configuration.UnleashDryRunKey:               true,
				configuration.UnleashThresholdMinAssessedKey: 10,
				configuration.UnleashThresholdMaxTimeoutsKey: 0,
				configuration.UnleashThresholdMCoverageKey:   90.0,
			},
			counts: map[mutator.Status]int{
				mutator.NotCovered: 3,
				mutator.Runnable:   1,
			},
			wantExit: 0,
		},
		{
			name: "skipped and equivalent only bypasses percentage but fails min-assessed",
			settings: map[string]any{
				configuration.UnleashThresholdEfficacyKey:    90.0,
				configuration.UnleashThresholdMCoverageKey:   90.0,
				configuration.UnleashThresholdMinAssessedKey: 1,
			},
			counts: map[mutator.Status]int{
				mutator.Skipped:    2,
				mutator.Equivalent: 1,
			},
			wantExit:   12,
			wantSubstr: []string{minAssessedZeroOfOne},
			wantInfo:   noAssessedMsg,
		},
		{
			name: "uncovered only shows no assessment and preserves percentage failure",
			settings: map[string]any{
				configuration.UnleashThresholdMCoverageKey:   50.0,
				configuration.UnleashThresholdMinAssessedKey: 1,
			},
			counts: map[mutator.Status]int{
				mutator.NotCovered: 3,
			},
			wantExit:   11,
			wantSubstr: []string{"below mutant coverage-threshold", minAssessedZeroOfOne},
			wantInfo:   noAssessedMsg,
		},
		{
			name: "efficacy exit 10 takes precedence while preserving count diagnostics",
			settings: map[string]any{
				configuration.UnleashThresholdEfficacyKey:    80.0,
				configuration.UnleashThresholdMCoverageKey:   80.0,
				configuration.UnleashThresholdMaxTimeoutsKey: 0,
			},
			counts: map[mutator.Status]int{
				mutator.Killed:     1,
				mutator.Lived:      1,
				mutator.NotCovered: 2,
				mutator.TimedOut:   2,
			},
			wantExit:   10,
			wantSubstr: []string{"below efficacy-threshold", "max-timeouts exceeded: 2 > 0"},
		},
		{
			name: "inconclusive only reports no assessment even when no limits fail",
			counts: map[mutator.Status]int{
				mutator.TimedOut: 2,
			},
			wantExit: 0,
			wantInfo: noAssessedMsg,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			out, _ := resetLimitTest(t)
			for k, v := range tc.settings {
				configuration.Set(k, v)
			}

			err := report.Do(runLimitResults(makeStatusMutants(tc.counts)))
			assertExitCode(t, err, tc.wantExit)
			if err != nil {
				for _, sub := range tc.wantSubstr {
					if !strings.Contains(err.Error(), sub) {
						t.Errorf("error = %q, want substring %q", err.Error(), sub)
					}
				}
			}
			if tc.wantInfo != "" && !strings.Contains(out.String(), tc.wantInfo) {
				t.Errorf("stdout = %q, want substring %q", out.String(), tc.wantInfo)
			}
		})
	}
}

func TestFeatureResultLimitsJSONV1AndWriteErrors(t *testing.T) {
	t.Run("writes valid json-v1 report before returning exit 12", func(t *testing.T) {
		resetLimitTest(t)
		outPath := filepath.Join(t.TempDir(), "report.json")
		configuration.Set(configuration.UnleashOutputKey, outPath)
		configuration.Set(configuration.UnleashOutputFormatKey, configuration.OutputFormatJSONV1)
		configuration.Set(configuration.UnleashThresholdMaxTimeoutsKey, 0)

		err := report.Do(runLimitResults(makeStatusMutants(map[mutator.Status]int{
			mutator.Killed:   1,
			mutator.TimedOut: 2,
		})))
		assertExitCode(t, err, 12)

		//nolint:gosec // Test reads its own temporary report file.
		raw, readErr := os.ReadFile(outPath)
		if readErr != nil {
			t.Fatalf("read %s: %v", outPath, readErr)
		}
		validateAgainstReportV1Schema(t, raw)

		var payload internal.V1Report
		if err := json.Unmarshal(raw, &payload); err != nil {
			t.Fatalf("unmarshal report: %v", err)
		}
		if payload.Assessment.State != v1StatePassed {
			t.Errorf("assessment.state = %q, want %q (percentage projection)", payload.Assessment.State, v1StatePassed)
		}
		if payload.Counts.TimedOut != 2 {
			t.Errorf("counts.timed_out = %d, want 2", payload.Counts.TimedOut)
		}
	})

	t.Run("empty json-v1 report is written and min-assessed failure survives", func(t *testing.T) {
		resetLimitTest(t)
		outPath := filepath.Join(t.TempDir(), "empty.json")
		configuration.Set(configuration.UnleashOutputKey, outPath)
		configuration.Set(configuration.UnleashOutputFormatKey, configuration.OutputFormatJSONV1)
		configuration.Set(configuration.UnleashThresholdMinAssessedKey, 1)

		err := report.Do(runLimitResults(nil))
		assertExitCode(t, err, 12)

		//nolint:gosec // Test reads its own temporary report file.
		raw, readErr := os.ReadFile(outPath)
		if readErr != nil {
			t.Fatalf("read %s: %v", outPath, readErr)
		}
		validateAgainstReportV1Schema(t, raw)
	})

	t.Run("write error takes precedence over result limit exit 12", func(t *testing.T) {
		resetLimitTest(t)
		dirPath := t.TempDir()
		configuration.Set(configuration.UnleashOutputKey, dirPath)
		configuration.Set(configuration.UnleashOutputFormatKey, configuration.OutputFormatJSONV1)
		configuration.Set(configuration.UnleashThresholdMinAssessedKey, 1)

		err := report.Do(runLimitResults(nil))
		if err == nil {
			t.Fatal("report.Do() error = nil, want write error")
		}
		var exitErr *execution.ExitError
		if errors.As(err, &exitErr) {
			t.Fatalf("report.Do() returned ExitError (%d) instead of write error: %v", exitErr.ExitCode(), err)
		}
	})

	t.Run("silent mode suppresses info but error still contains all violations", func(t *testing.T) {
		out, _ := resetLimitTest(t)
		configuration.Set(configuration.ChangelingSilentKey, true)
		configuration.Set(configuration.UnleashThresholdMaxNotViableKey, 0)
		configuration.Set(configuration.UnleashThresholdMinAssessedKey, 1)

		err := report.Do(runLimitResults(makeStatusMutants(map[mutator.Status]int{
			mutator.NotViable: 2,
		})))
		assertExitCode(t, err, 12)
		if out.Len() != 0 {
			t.Errorf("silent stdout = %q, want empty", out.String())
		}
		if !strings.Contains(err.Error(), "max-not-viable exceeded: 2 > 0") ||
			!strings.Contains(err.Error(), minAssessedZeroOfOne) {
			t.Errorf("error = %q, want both violations", err.Error())
		}
	})
}
