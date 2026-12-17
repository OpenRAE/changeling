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

package engine_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/google/go-cmp/cmp"

	"github.com/OpenRAE/go-rae-gremlins/internal/configuration"
	"github.com/OpenRAE/go-rae-gremlins/internal/coverage"
	"github.com/OpenRAE/go-rae-gremlins/internal/engine"
	"github.com/OpenRAE/go-rae-gremlins/internal/engine/workdir"
	"github.com/OpenRAE/go-rae-gremlins/internal/engine/workerpool"
	"github.com/OpenRAE/go-rae-gremlins/internal/gomodule"
	"github.com/OpenRAE/go-rae-gremlins/internal/mutator"
	"github.com/OpenRAE/go-rae-gremlins/internal/report"
)

type goldenIDInput struct {
	modName   string
	modFile   string
	mutType   string
	origRange string
	editKind  string
	editTo    string
	editVals  []string
	startOff  int
	endOff    int
}

func expectedGoldenID(t *testing.T, in goldenIDInput) string {
	t.Helper()
	origSum := sha256.Sum256([]byte(in.origRange))
	origHex := hex.EncodeToString(origSum[:])
	editVals := in.editVals
	if editVals == nil {
		//nolint:revive // enforce-slice-style: encoding/json encodes a nil slice as null, and the tuple requires [].
		editVals = make([]string, 0)
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	tuple := []any{
		"gremlins-mutant-v1",
		in.modName,
		in.modFile,
		in.startOff,
		in.endOff,
		in.mutType,
		origHex,
		[]any{in.editKind, in.editTo, editVals},
	}
	if err := enc.Encode(tuple); err != nil {
		t.Fatalf("encode golden tuple: %v", err)
	}
	raw := bytes.TrimSuffix(buf.Bytes(), []byte("\n"))
	sum := sha256.Sum256(raw)

	return "gremlins-mutant-v1:" + hex.EncodeToString(sum[:])
}

func TestFeatureMutantIDMatchesGoldenVectorsAndDistinguishesMutations(t *testing.T) {
	const (
		goldenMod  = "example.com/golden"
		goldenFile = "check.go"
		src        = "package p\n\nfunc Check(x int, ok bool) (int, error) {\n" +
			"\tif !ok && x >= 10 {\n\t\treturn x, nil\n\t}\n" +
			"\treturn 2, nil\n}\n\nfunc Touch() {\n\t_ = 1\n}\n"
	)

	viperSet(map[string]any{
		configuration.UnleashDryRunKey:                              true,
		configuration.MutantTypeEnabledKey(mutator.InvertLogical):   true,
		configuration.MutantTypeEnabledKey(mutator.ExtremeVoid):     true,
		configuration.MutantTypeEnabledKey(mutator.ExtremeZero):     true,
		configuration.MutantTypeEnabledKey(mutator.ExtremeConstant): true,
	})
	defer viperReset()

	mod := gomodule.GoModule{Name: goldenMod, Root: ".", CallingDir: "."}
	sys := fstest.MapFS{goldenFile: {Data: []byte(src)}}
	res := runEngine(t, engine.New(mod, engine.CodeData{}, newJobDealerStub(t), engine.WithDirFs(sys)))

	seenIDs := make(map[string]bool, len(res.Mutants))
	for _, m := range res.Mutants {
		if seenIDs[m.ID] {
			t.Errorf("duplicate mutant ID %q", m.ID)
		}
		seenIDs[m.ID] = true
	}

	geqStart := strings.Index(src, ">=")
	notStart := strings.Index(src, "!ok")
	checkStart := strings.Index(src, "func Check")
	checkEnd := strings.Index(src, "\n\nfunc Touch")
	touchStart := strings.Index(src, "func Touch")
	touchEnd := len(src) - 1

	wantBoundary := expectedGoldenID(t, goldenIDInput{
		modName: goldenMod, modFile: goldenFile, startOff: geqStart, endOff: geqStart + 2,
		mutType: "CONDITIONALS_BOUNDARY", origRange: ">=", editKind: report.EditReplaceToken, editTo: ">",
	})
	// Freeze the exact golden vector string for replace_token so format drift is impossible.
	const frozenBoundaryID = "gremlins-mutant-v1:8c70a35cd2626d4aec3b0d4d2a9bcb3b5ac6b171e05ac7ab1110f1f7e8a1b1a7"
	if wantBoundary != frozenBoundaryID {
		t.Errorf("computed boundary ID = %s, want frozen %s", wantBoundary, frozenBoundaryID)
	}

	wantNegation := expectedGoldenID(t, goldenIDInput{
		modName: goldenMod, modFile: goldenFile, startOff: geqStart, endOff: geqStart + 2,
		mutType: "CONDITIONALS_NEGATION", origRange: ">=", editKind: report.EditReplaceToken, editTo: "<",
	})
	if wantBoundary == wantNegation {
		t.Fatal("CONDITIONALS_BOUNDARY and CONDITIONALS_NEGATION at one site produced identical IDs")
	}

	wantDoubleNeg := expectedGoldenID(t, goldenIDInput{
		modName: goldenMod, modFile: goldenFile, startOff: notStart, endOff: notStart + 1,
		mutType: "INVERT_LOGICAL", origRange: "!", editKind: report.EditDoubleNegation,
	})
	wantExtremeZero := expectedGoldenID(t, goldenIDInput{
		modName: goldenMod, modFile: goldenFile, startOff: checkStart, endOff: checkEnd,
		mutType: mutator.ExtremeZero.String(), origRange: src[checkStart:checkEnd],
		editKind: report.EditAddReturn, editVals: []string{"0", "nil"},
	})
	wantExtremeConst := expectedGoldenID(t, goldenIDInput{
		modName: goldenMod, modFile: goldenFile, startOff: checkStart, endOff: checkEnd,
		mutType: "EXTREME_CONSTANT", origRange: src[checkStart:checkEnd],
		editKind: report.EditAddReturn, editVals: []string{"1", "nil"},
	})
	wantExtremeVoid := expectedGoldenID(t, goldenIDInput{
		modName: goldenMod, modFile: goldenFile, startOff: touchStart, endOff: touchEnd,
		mutType: "EXTREME_VOID", origRange: src[touchStart:touchEnd], editKind: report.EditAddReturn,
	})

	gotIDs := make(map[string]bool, len(res.Mutants))
	for _, m := range res.Mutants {
		gotIDs[m.ID] = true
	}
	for name, wantID := range map[string]string{
		"conditionals_boundary": wantBoundary,
		"conditionals_negation": wantNegation,
		"double_negation":       wantDoubleNeg,
		"extreme_zero":          wantExtremeZero,
		"extreme_constant":      wantExtremeConst,
		"extreme_void":          wantExtremeVoid,
	} {
		if !gotIDs[wantID] {
			t.Errorf("missing expected ID for %s: want %s in %v", name, wantID, gotIDs)
		}
	}

	// Changing production range bytes must change the ID.
	editedSrc := strings.Replace(src, "x >= 10", "x <= 10", 1)
	editedRes := runEngine(t, engine.New(
		mod, engine.CodeData{}, newJobDealerStub(t),
		engine.WithDirFs(fstest.MapFS{goldenFile: {Data: []byte(editedSrc)}}),
	))
	for _, m := range editedRes.Mutants {
		if m.ID == wantBoundary {
			t.Errorf("changed operator bytes kept old ID %s", wantBoundary)
		}
	}
}

type barrierExecutor struct {
	mut   mutator.Mutator
	outCh chan<- engine.ExecutorResult
	wg    *sync.WaitGroup
	ready chan struct{}
	goCh  <-chan struct{}
}

func (b *barrierExecutor) Start(_ context.Context, _ *workerpool.Worker) {
	defer b.wg.Done()
	close(b.ready)
	<-b.goCh
	b.outCh <- engine.ExecutorResult{Mutant: b.mut}
}

type reversingDealer struct {
	mu      sync.Mutex
	ready   []chan struct{}
	release []chan struct{}
	total   int
}

func newReversingDealer(total int) *reversingDealer {
	d := &reversingDealer{
		total:   total,
		ready:   make([]chan struct{}, total),
		release: make([]chan struct{}, total),
	}
	for i := range total {
		d.ready[i] = make(chan struct{})
		d.release[i] = make(chan struct{})
	}
	go func() {
		for i := range total {
			<-d.ready[i]
		}
		for i := total - 1; i >= 0; i-- {
			close(d.release[i])
		}
	}()

	return d
}

func (d *reversingDealer) NewExecutor(
	mut mutator.Mutator, outCh chan<- engine.ExecutorResult, wg *sync.WaitGroup,
) workerpool.Executor {
	d.mu.Lock()
	idx := len(d.ready) - d.total
	d.total--
	d.mu.Unlock()

	return &barrierExecutor{
		mut:   mut,
		outCh: outCh,
		wg:    wg,
		ready: d.ready[idx],
		goCh:  d.release[idx],
	}
}

func TestFeatureMutantIDStaysStableAcrossScanRootsWorkerOrderAndTestEdits(t *testing.T) {
	const prodSrc = "package sub\n\nfunc Add(a, b int) int {\n\tif a >= b {\n\t\treturn a + b\n\t}\n\treturn a - b\n}\n"
	viperSet(map[string]any{
		configuration.UnleashDryRunKey:  true,
		configuration.UnleashWorkersKey: 8,
	})
	defer viperReset()

	rootMod := gomodule.GoModule{Name: "example.com/repo", Root: "/checkout/one", CallingDir: "."}
	rootFS := fstest.MapFS{
		"internal/sub/calc.go":      {Data: []byte(prodSrc)},
		"internal/sub/calc_test.go": {Data: []byte("package sub\n")},
	}
	rootRes := runEngine(t, engine.New(rootMod, engine.CodeData{}, newJobDealerStub(t), engine.WithDirFs(rootFS)))
	if len(rootRes.Mutants) < 3 {
		t.Fatalf("expected at least 3 mutants, got %d", len(rootRes.Mutants))
	}

	// Subdirectory scan from another checkout path and with edited test files.
	subMod := gomodule.GoModule{
		Name:       "example.com/repo",
		Root:       "/another/checkout",
		CallingDir: filepath.Join("internal", "sub"),
	}
	editedTest := "package sub\n\nimport \"testing\"\n\nfunc TestEdited(t *testing.T) {}\n"
	subFS := fstest.MapFS{
		"calc.go":      {Data: []byte(prodSrc)},
		"calc_test.go": {Data: []byte(editedTest)},
	}
	revDealer := newReversingDealer(len(rootRes.Mutants))
	subRes := runEngine(t, engine.New(subMod, engine.CodeData{}, revDealer, engine.WithDirFs(subFS)))

	type summary struct {
		Func  string
		ID    string
		File  string
		Type  string
		Range report.Range
	}
	summarize := func(ms []report.Completed) []summary {
		out := make([]summary, len(ms))
		for i, m := range ms {
			fn := ""
			if m.Function != nil {
				fn = *m.Function
			}
			out[i] = summary{ID: m.ID, File: m.ModuleFile, Func: fn, Type: m.Type.String(), Range: m.Range}
		}
		slices.SortFunc(out, func(a, b summary) int { return strings.Compare(a.ID, b.ID) })

		return out
	}

	if diff := cmp.Diff(summarize(rootRes.Mutants), summarize(subRes.Mutants)); diff != "" {
		t.Errorf(
			"identities or physical metadata changed across scan root / test edit / worker order (-root +sub):\n%s",
			diff,
		)
	}
	if rootRes.Mutants[0].Source.File != "internal/sub/calc.go" {
		t.Errorf("root scan Source.File = %q, want internal/sub/calc.go", rootRes.Mutants[0].Source.File)
	}
	if subRes.Mutants[0].Source.File != "calc.go" {
		t.Errorf("subdir scan Source.File = %q, want calc.go", subRes.Mutants[0].Source.File)
	}
}

func TestFeatureDiscoveryCapturesPhysicalCoordinatesFunctionsAndOptInEditText(t *testing.T) {
	const src = "package p\n\n//line virtual/gen.go:900\nvar top = 1 + 2\n\n" +
		"type Box[T any] struct{}\n\nfunc (b *Box[T]) Check(flag bool) int {\n" +
		"\tfn := func() bool { return !flag }\n" +
		"\tif fn() && \"é😀\" != \"\" {\n\t\treturn 1\n\t}\n\treturn 0\n}\n"

	runWithEdit := func(t *testing.T, editText bool) []report.Completed {
		t.Helper()
		viperSet(map[string]any{
			configuration.UnleashDryRunKey:                            true,
			configuration.UnleashOutputEditTextKey:                    editText,
			configuration.MutantTypeEnabledKey(mutator.InvertLogical): true,
			configuration.MutantTypeEnabledKey(mutator.ExtremeZero):   true,
		})
		defer viperReset()

		mod := gomodule.GoModule{Name: "example.com/coords", Root: ".", CallingDir: "."}
		sys := fstest.MapFS{"dir/box.go": {Data: []byte(src)}}
		res := runEngine(t, engine.New(mod, engine.CodeData{}, newJobDealerStub(t), engine.WithDirFs(sys)))

		return res.Mutants
	}

	withoutEdit := runWithEdit(t, false)
	checkDiscoveryCoordinates(t, src, withoutEdit)

	withEdit := runWithEdit(t, true)
	checkDiscoveryEditText(t, withEdit)
}

func checkMutantDiscoveryDefaults(t *testing.T, m report.Completed) {
	t.Helper()
	if m.Edit != nil {
		t.Errorf("Edit = %+v when output-edit-text is false, want nil", m.Edit)
	}
	if m.Source.Text != nil {
		t.Error("Source.Text retained without HTML report")
	}
	if m.ModuleFile != "dir/box.go" {
		t.Errorf("ModuleFile = %q, want dir/box.go", m.ModuleFile)
	}
	if !strings.Contains(filepath.ToSlash(m.Position.Filename), "virtual/gen.go") {
		t.Errorf("legacy Position.Filename = %q, want directive-adjusted virtual/gen.go", m.Position.Filename)
	}
}

func checkDiscoveryCoordinates(t *testing.T, src string, mutants []report.Completed) {
	t.Helper()
	if len(mutants) == 0 {
		t.Fatal("expected mutants, got none")
	}
	var sawTop, sawNestedNeg, sawUnicodeNeq, sawExtreme bool
	for _, m := range mutants {
		checkMutantDiscoveryDefaults(t, m)
		switch gotSlice := src[m.Range.StartOffset:m.Range.EndOffset]; {
		case m.Type == mutator.ArithmeticBase && gotSlice == "+":
			sawTop = true
			checkTopLevelPlus(t, m)
		case m.Type == mutator.InvertLogical && gotSlice == "!":
			sawNestedNeg = true
			checkFuncName(t, "nested closure", m.Function, "Box.Check")
		case m.Type == mutator.ConditionalsNegation && gotSlice == "!=":
			sawUnicodeNeq = true
			checkUnicodeByteColumns(t, m.Range)
		case m.Type == mutator.ExtremeZero:
			sawExtreme = true
			checkFuncName(t, "extreme mutant", m.Function, "Box.Check")
		default:
		}
	}
	if !sawTop || !sawNestedNeg || !sawUnicodeNeq || !sawExtreme {
		t.Errorf("missing expected cases: top=%t nestedNeg=%t unicode=%t extreme=%t",
			sawTop, sawNestedNeg, sawUnicodeNeq, sawExtreme)
	}
}

func checkTopLevelPlus(t *testing.T, m report.Completed) {
	t.Helper()
	if m.Function != nil {
		t.Errorf("package-level initializer Function = %q, want nil", *m.Function)
	}
	if m.Range.StartLine != 4 {
		t.Errorf("physical StartLine = %d, want 4 despite //line 900", m.Range.StartLine)
	}
}

func checkFuncName(t *testing.T, label string, got *string, want string) {
	t.Helper()
	if got == nil || *got != want {
		t.Errorf("%s Function = %v, want %s", label, got, want)
	}
}

func checkUnicodeByteColumns(t *testing.T, r report.Range) {
	t.Helper()
	wantCol := 1 + len("\tif fn() && \"é😀\" ")
	if r.StartColumn != wantCol || r.EndColumn != wantCol+2 {
		t.Errorf("Unicode byte columns = [%d, %d), want [%d, %d)",
			r.StartColumn, r.EndColumn, wantCol, wantCol+2)
	}
}

func checkDiscoveryEditText(t *testing.T, withEdit []report.Completed) {
	t.Helper()
	editsByType := make(map[mutator.Type]report.EditText)
	for _, m := range withEdit {
		if m.Edit == nil {
			t.Fatalf("mutant %s missing Edit when output-edit-text is true", m.ID)
		}
		if m.Source.Text != nil {
			t.Error("Source.Text retained for output-edit-text; only EditText should be retained")
		}
		if m.Edit.Kind == report.EditDoubleNegation || m.Type != mutator.InvertLogical {
			editsByType[m.Type] = *m.Edit
		}
	}
	if got := editsByType[mutator.InvertLogical]; got.Kind != report.EditDoubleNegation ||
		got.Original != "!" || got.Replacement != "!!" {
		t.Errorf("double_negation edit = %+v, want ! -> !!", got)
	}
	if got := editsByType[mutator.ExtremeZero]; got.Kind != report.EditAddReturn ||
		!strings.HasPrefix(got.Original, "func (b *Box[T]) Check") || got.Replacement != "return 0" {
		t.Errorf("add_return edit = %+v, want func range and 'return 0'", got)
	}
}

type fakeTestSelector map[string]bool

func (f fakeTestSelector) Mapped(pkg string) bool { return f[pkg] }

type fakeTestProfiles struct {
	profiles map[coverage.TestID]coverage.Profile
	order    []coverage.TestID
}

func (f fakeTestProfiles) Tests() []coverage.TestID                    { return f.order }
func (f fakeTestProfiles) Profile(id coverage.TestID) coverage.Profile { return f.profiles[id] }

const execTestMod = "example.com/exec"

func setupExecFixtureDir(t *testing.T) (string, gomodule.GoModule, coverage.Profile) {
	t.Helper()
	const src = "package p\n\nfunc Calc(a, b int) int {\n\tif a >= b {\n\t\treturn a + b\n\t}\n\treturn 0\n}\n"
	root := t.TempDir()
	goModBytes := []byte("module " + execTestMod + "\n\ngo 1.26.0\n")
	if err := os.WriteFile(filepath.Join(root, "go.mod"), goModBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "p.go"), []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	mod := gomodule.GoModule{Name: execTestMod, Root: root, CallingDir: "."}
	prof := coverage.Profile{"p.go": {{StartLine: 4, StartCol: 2, EndLine: 6, EndCol: 3}}}

	return root, mod, prof
}

func assertSelectedOrUncoveredMutants(t *testing.T, mutants []report.Completed) {
	t.Helper()
	var sawGoTestSelected bool
	wantSel := report.TestSelection{
		Mode:     report.SelectionSelected,
		Packages: []string{execTestMod},
		Tests:    []string{execTestMod + ".TestCalc"},
	}
	for _, m := range mutants {
		switch m.Status {
		case mutator.Lived, mutator.Killed:
			sawGoTestSelected = true
			if m.Execution.Method != report.ExecutionGoTest ||
				m.Execution.Elapsed == nil || *m.Execution.Elapsed < 0 {
				t.Errorf("executed mutant Execution = %+v, want go_test with non-negative Elapsed", m.Execution)
			}
			if diff := cmp.Diff(wantSel, m.Execution.TestSelection); diff != "" {
				t.Errorf("TestSelection mismatch (-want +got):\n%s", diff)
			}
		case mutator.NotCovered:
			if m.Execution.Method != report.ExecutionNone || m.Execution.Elapsed != nil ||
				m.Execution.TestSelection.Mode != report.SelectionNotRun {
				t.Errorf("uncovered mutant Execution = %+v, want none/nil/not_run", m.Execution)
			}
		case mutator.Runnable, mutator.Skipped, mutator.NotViable,
			mutator.TimedOut, mutator.MemoryError, mutator.Equivalent:
		default:
		}
	}
	if !sawGoTestSelected {
		t.Error("expected at least one go_test selected mutant")
	}
}

func assertIntegrationMutants(t *testing.T, mutants []report.Completed) {
	t.Helper()
	var sawWholeSuites bool
	wantSel := report.TestSelection{
		Mode:     report.SelectionWholeSuites,
		Packages: []string{"./..."},
	}
	for _, m := range mutants {
		if m.Execution.Method != report.ExecutionGoTest {
			continue
		}
		sawWholeSuites = true
		if diff := cmp.Diff(wantSel, m.Execution.TestSelection); diff != "" {
			t.Errorf("integration TestSelection mismatch (-want +got):\n%s", diff)
		}
	}
	if !sawWholeSuites {
		t.Error("expected at least one integration go_test mutant")
	}
}

func TestFeatureExecutorsRecordActualExecutionMethodTimingAndSelection(t *testing.T) {
	t.Run("go_test selected and not_run uncovered", func(t *testing.T) {
		root, mod, prof := setupExecFixtureDir(t)
		viperSet(map[string]any{
			configuration.UnleashTestSelectionKey: true,
			configuration.UnleashWorkersKey:       1,
		})
		defer viperReset()

		testID := coverage.TestID{Pkg: execTestMod, Name: "TestCalc"}
		codeData := engine.CodeData{
			Cov: prof,
			Tests: fakeTestProfiles{
				order:    []coverage.TestID{testID},
				profiles: map[coverage.TestID]coverage.Profile{testID: prof},
			},
		}
		wdd := workdir.NewCachedDealer(t.TempDir(), root)
		t.Cleanup(wdd.Clean)
		dealer, err := engine.NewExecutorDealer(
			mod, wdd, t.TempDir(), coverage.Result{Elapsed: expectedTimeout, Peak: 64 << 20},
			engine.WithExecContext(fakeExecCommandSuccess),
			engine.WithTestSelection(fakeTestSelector{execTestMod: true}),
		)
		if err != nil {
			t.Fatalf("NewExecutorDealer error = %v", err)
		}

		res := runEngine(t, engine.New(mod, codeData, dealer))
		assertSelectedOrUncoveredMutants(t, res.Mutants)
	})

	t.Run("integration mode records module-wide package scope", func(t *testing.T) {
		root, mod, prof := setupExecFixtureDir(t)
		viperSet(map[string]any{
			configuration.UnleashIntegrationMode: true,
			configuration.UnleashWorkersKey:      1,
		})
		defer viperReset()

		wdd := workdir.NewCachedDealer(t.TempDir(), root)
		t.Cleanup(wdd.Clean)
		dealer, err := engine.NewExecutorDealer(
			mod, wdd, t.TempDir(), coverage.Result{Elapsed: expectedTimeout, Peak: 64 << 20},
			engine.WithExecContext(fakeExecCommandSuccess),
		)
		if err != nil {
			t.Fatalf("NewExecutorDealer error = %v", err)
		}

		res := runEngine(t, engine.New(mod, engine.CodeData{Cov: prof}, dealer))
		assertIntegrationMutants(t, res.Mutants)
	})
}

func TestFeatureRunSnapshotsScopeEvenWhenSelectionIsEmpty(t *testing.T) {
	viperSet(map[string]any{
		configuration.UnleashDryRunKey:        true,
		configuration.UnleashDescartesKey:     true,
		configuration.UnleashSchemataKey:      true,
		configuration.UnleashTestSelectionKey: true,
		configuration.UnleashCrossPackageKey:  true,
		configuration.UnleashDiffRef:          "origin/dev",
		configuration.UnleashTagsKey:          "linux,integration",
		configuration.UnleashCoverPkgKey:      "./internal/a, ./internal/b",
		configuration.UnleashExcludeFiles:     []string{"_mock\\.go$"},
	})
	defer viperReset()

	targets, err := engine.NewTargets([]string{"^sub/"}, []string{"^DoesNotExist$"})
	if err != nil {
		t.Fatalf("NewTargets error = %v", err)
	}
	mod := gomodule.GoModule{Name: "example.com/scope", Root: "/repo", CallingDir: filepath.Join("internal", "pkg")}
	sys := fstest.MapFS{"sub/a.go": {Data: []byte("package sub\n\nfunc Real() { _ = 1 }\n")}}
	res := runEngine(t, engine.New(mod, engine.CodeData{Targets: targets}, newJobDealerStub(t), engine.WithDirFs(sys)))

	if len(res.Mutants) != 0 {
		t.Fatalf("Mutants = %d, want 0", len(res.Mutants))
	}
	want := report.Scope{
		ScanDir:          "internal/pkg",
		Diff:             "origin/dev",
		IncludeFiles:     []string{"^sub/"},
		IncludeFunctions: []string{"^DoesNotExist$"},
		ExcludeFiles:     []string{"_mock\\.go$"},
		MutationTypes: []string{
			mutator.ExtremeVoid.String(),
			mutator.ExtremeZero.String(),
			mutator.ExtremeConstant.String(),
		},
		Tags:          []string{"linux", "integration"},
		CoverPackages: []string{"./internal/a", "./internal/b"},
		DryRun:        true,
		Descartes:     true,
		Schemata:      true,
		TestSelection: true,
		CrossPackage:  true,
	}
	if diff := cmp.Diff(want, res.Scope); diff != "" {
		t.Errorf("Scope mismatch (-want +got):\n%s", diff)
	}
}
