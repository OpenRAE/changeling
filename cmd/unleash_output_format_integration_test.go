//go:build integration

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

package cmd

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func testGoBuildCache(t *testing.T) string {
	t.Helper()
	out, err := exec.CommandContext(t.Context(), "go", "env", "GOCACHE").Output()
	if err != nil {
		t.Fatalf("go env GOCACHE: %v", err)
	}

	return strings.TrimSpace(string(out))
}

type cliV1Report struct {
	GoModule   string `json:"go_module"`
	Assessment struct {
		State  string `json:"state"`
		Reason string `json:"reason"`
	} `json:"assessment"`
	Scope struct {
		ScanDir string `json:"scan_dir"`
	} `json:"scope"`
	Mutants []struct {
		Function       *string  `json:"function"`
		ElapsedSeconds *float64 `json:"elapsed_seconds"`
		Edit           *struct {
			Kind        string `json:"kind"`
			Original    string `json:"original"`
			Replacement string `json:"replacement"`
		} `json:"edit"`
		ID              string `json:"id"`
		Type            string `json:"type"`
		File            string `json:"file"`
		Status          string `json:"status"`
		ExecutionMethod string `json:"execution_method"`
	} `json:"mutants"`
	Counts struct {
		Total  int `json:"total"`
		Killed int `json:"killed"`
	} `json:"counts"`
	SchemaVersion int `json:"schema_version"`
}

func writeV1IntegrationModule(t *testing.T) string {
	t.Helper()
	modDir := t.TempDir()
	files := map[string]string{
		goModFile: "module example.com/v1e2e\n\ngo 1.26.0\n",
		filepath.Join("sub", "calc.go"): "package sub\n\n" +
			"func Add(a, b int) int { return a + b }\n",
		filepath.Join("sub", "calc_test.go"): "package sub\n\nimport \"testing\"\n\n" +
			"func TestAdd(t *testing.T) {\n" +
			"\tif got := Add(2, 3); got != 5 {\n" +
			"\t\tt.Fatalf(\"Add(2, 3) = %d, want 5\", got)\n" +
			"\t}\n" +
			"}\n",
		".changeling.yaml": "",
	}
	for name, content := range files {
		full := filepath.Join(modDir, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	return modDir
}

func runUnleashV1CLI(t *testing.T, outFile string, args ...string) cliV1Report {
	t.Helper()
	initIsolatedConfiguration(t, "")
	c, err := newUnleashCmd(context.Background())
	if err != nil {
		t.Fatalf("newUnleashCmd() error = %v", err)
	}
	c.cmd.SetArgs(args)
	if err := c.cmd.Execute(); err != nil {
		t.Fatalf("Execute(%v) error = %v", args, err)
	}
	//nolint:gosec // test reads its own temporary report output
	raw, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("read %s: %v", outFile, err)
	}
	var rep cliV1Report
	if err := json.Unmarshal(raw, &rep); err != nil {
		t.Fatalf("decode %s: %v", outFile, err)
	}

	return rep
}

func TestFeatureUnleashWritesJSONV1PopulatedAndEmptyReportsEndToEnd(t *testing.T) {
	modDir := writeV1IntegrationModule(t)
	t.Chdir(modDir)
	t.Setenv("GOCACHE", testGoBuildCache(t))

	outFile := filepath.Join(t.TempDir(), "report.json")

	// 1. Populated root scan with edit text.
	rootRep := runUnleashV1CLI(
		t, outFile,
		"--output", outFile,
		"--output-format", "json-v1",
		"--output-edit-text",
		modDir,
	)
	if rootRep.SchemaVersion != 1 || rootRep.GoModule != "example.com/v1e2e" {
		t.Fatalf("root report header = %+v", rootRep)
	}
	if rootRep.Counts.Total != 1 || rootRep.Counts.Killed != 1 || len(rootRep.Mutants) != 1 {
		t.Fatalf("root report counts/mutants = %+v / %d, want 1 killed mutant", rootRep.Counts, len(rootRep.Mutants))
	}
	m := rootRep.Mutants[0]
	assertPopulatedCLIMutant(t, m.ID, m.File, m.ExecutionMethod, m.Function, m.ElapsedSeconds)
	if m.Edit == nil || m.Edit.Original != "+" || m.Edit.Replacement != "-" {
		t.Errorf("unexpected populated mutant edit: %+v", m.Edit)
	}

	// 2. Subdirectory scan with schemata and test-selection must yield the exact same mutant ID.
	subRep := runUnleashV1CLI(
		t, outFile,
		"--output", outFile,
		"--output-format", "json-v1",
		"--schemata",
		"--test-selection",
		filepath.Join(modDir, "sub"),
	)
	if len(subRep.Mutants) != 1 || subRep.Mutants[0].ID != m.ID {
		t.Errorf("subdirectory scan mutant = %+v, want stable ID %s", subRep.Mutants, m.ID)
	}
	if subRep.Scope.ScanDir != "sub" || subRep.Mutants[0].Edit != nil {
		t.Errorf(
			"subdirectory scope/edit = %q / %+v, want scan_dir 'sub' and nil edit",
			subRep.Scope.ScanDir, subRep.Mutants[0].Edit,
		)
	}

	// 3. Empty selection overwrites the previous populated report at outFile.
	emptyRep := runUnleashV1CLI(
		t, outFile,
		"--output", outFile,
		"--output-format", "json-v1",
		"--include-functions", "^NoSuchFunction$",
		modDir,
	)
	if emptyRep.Counts.Total != 0 || len(emptyRep.Mutants) != 0 {
		t.Errorf("empty selection counts/mutants = %+v / %d, want 0", emptyRep.Counts, len(emptyRep.Mutants))
	}
	if emptyRep.Assessment.State != "not_assessed" || emptyRep.Assessment.Reason != "empty_selection" {
		t.Errorf("empty selection assessment = %+v, want not_assessed/empty_selection", emptyRep.Assessment)
	}
}

func assertPopulatedCLIMutant(t *testing.T, id, file, method string, fn *string, elapsed *float64) {
	t.Helper()
	if !strings.HasPrefix(id, "gremlins-mutant-v1:") || file != "sub/calc.go" {
		t.Errorf("populated mutant id/file = %q / %q", id, file)
	}
	if fn == nil || *fn != "Add" {
		t.Errorf("populated mutant function = %v, want Add", fn)
	}
	if method != "go_test" || elapsed == nil {
		t.Errorf("populated mutant execution = %q / %v, want go_test with elapsed", method, elapsed)
	}
}
