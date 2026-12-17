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

package engine

import (
	"context"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"testing"

	"github.com/OpenRAE/go-rae-gremlins/internal/coverage"
	"github.com/OpenRAE/go-rae-gremlins/internal/gomodule"
	"github.com/OpenRAE/go-rae-gremlins/internal/mutator"
	"github.com/OpenRAE/go-rae-gremlins/internal/report"
	"github.com/OpenRAE/go-rae-gremlins/internal/schemata"
)

type noEditSpec struct {
	tokenSpec
}

func (noEditSpec) edit(*NodeToken) (schemata.Edit, bool) {
	return schemata.Edit{}, false
}

func TestFeatureComputeMutantIdentityRejectsInvalidInputs(t *testing.T) {
	const (
		src             = "package p\n\nfunc F(x int) int { return x + 1 }\n"
		identityTestMod = "example.com/p"
	)
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, moduleFile, src, parser.ParseComments)
	if err != nil {
		t.Fatalf("ParseFile error = %v", err)
	}
	var addNode *NodeToken
	inspectTokens(file, fileScope{}, func(n *NodeToken) bool {
		if n.Tok() == token.ADD {
			addNode = n

			return false
		}

		return true
	})
	if addNode == nil {
		t.Fatal("found no ADD node")
	}

	brokenReg := &registry{
		byType: map[mutator.Type]spec{
			mutator.ArithmeticBase: noEditSpec{tokenSpec{
				mt:           mutator.ArithmeticBase,
				replacements: map[token.Token]token.Token{token.ADD: token.SUB},
			}},
		},
	}

	testCases := map[string]struct {
		reg      *registry
		mod      gomodule.GoModule
		fileName string
	}{
		"empty module name": {
			mod:      gomodule.GoModule{Root: ".", CallingDir: "."},
			fileName: moduleFile,
			reg:      builtins,
		},
		"escaping calling directory": {
			mod:      gomodule.GoModule{Name: identityTestMod, Root: ".", CallingDir: ".."},
			fileName: moduleFile,
			reg:      builtins,
		},
		"escaping file path": {
			mod:      gomodule.GoModule{Name: identityTestMod, Root: ".", CallingDir: "."},
			fileName: "../p.go",
			reg:      builtins,
		},
		"spec without edit": {
			mod:      gomodule.GoModule{Name: identityTestMod, Root: ".", CallingDir: "."},
			fileName: moduleFile,
			reg:      brokenReg,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			pf := &parsedFile{set: set, name: tc.fileName}
			if _, err := computeMutantIdentity(
				tc.mod, pf, []byte(src), tc.reg, addNode, mutator.ArithmeticBase, false,
			); err == nil {
				t.Errorf("computeMutantIdentity(%s) error = nil, want error", name)
			}
		})
	}
}

func prepareSchemataExecutionTestPlan(
	_ context.Context, cfg schemata.BuildConfig, cands []schemata.Candidate, _ schemata.NullRunFunc,
) (schemata.Plan, error) {
	var placed []schemata.Placed
	var netted []schemata.Netted
	placedMain := false
	for i, c := range cands {
		switch {
		case c.Pkg == modulePath+"/notests":
			placed = append(placed, schemata.Placed{Index: i, ID: i + 1})
		case !placedMain:
			placedMain = true
			placed = append(placed, schemata.Placed{Index: i, ID: i + 1})
		default:
			netted = append(netted, schemata.Netted{Index: i, Reason: "fallback"})
		}
	}

	return schemata.Plan{
		Placed: placed,
		Netted: netted,
		Build: schemata.Build{
			Dir:      cfg.CopyDir,
			Src:      cfg.WorkDir,
			Binaries: map[string]string{modulePath: os.Args[0]},
			NoTests:  map[string]bool{modulePath + "/notests": true},
		},
	}, nil
}

func assertSchemataExecutionMethods(t *testing.T, mutants []report.Completed) {
	t.Helper()
	methods := make(map[string]int)
	for _, m := range mutants {
		methods[m.Execution.Method]++
		switch m.Execution.Method {
		case report.ExecutionSchemata, report.ExecutionGoTest:
			if m.Execution.Elapsed == nil || m.Execution.TestSelection.Mode != report.SelectionWholeSuites {
				t.Errorf(
					"mutant %s (%s) Execution = %+v, want non-nil Elapsed and whole_suites",
					m.ID, m.Execution.Method, m.Execution,
				)
			}
		case report.ExecutionNone:
			if m.Execution.Elapsed != nil || m.Execution.TestSelection.Mode != report.SelectionNotRun {
				t.Errorf("none mutant %s Execution = %+v, want nil Elapsed and not_run", m.ID, m.Execution)
			}
		default:
			t.Errorf("unexpected execution method %q", m.Execution.Method)
		}
	}
	if methods[report.ExecutionSchemata] == 0 ||
		methods[report.ExecutionGoTest] == 0 ||
		methods[report.ExecutionNone] == 0 {
		t.Errorf("observed methods = %v, want schemata, go_test fallback, and none", methods)
	}
}

func TestFeatureSchemataExecutionFactsDistinguishPlacedFallbackAndNoTests(t *testing.T) {
	fix := newSchemataRunFixture(t, "ok", prepareSchemataExecutionTestPlan)
	subDir := filepath.Join(fix.root, "notests")
	if err := os.MkdirAll(subDir, 0o700); err != nil {
		t.Fatal(err)
	}
	noTestsSrc := []byte("package notests\n\nfunc N(x int) int { return x + 1 }\n")
	if err := os.WriteFile(filepath.Join(subDir, "n.go"), noTestsSrc, 0o600); err != nil {
		t.Fatal(err)
	}

	cov := coverage.Profile{
		moduleFile:     {{StartLine: 3, StartCol: 1, EndLine: 5, EndCol: 50}},
		"notests/n.go": {{StartLine: 3, StartCol: 1, EndLine: 3, EndCol: 40}},
	}
	eng := New(fix.dealer.mod, CodeData{Cov: cov}, fix.dealer)
	res, err := eng.Run(context.Background())
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	assertSchemataExecutionMethods(t, res.Mutants)
}
