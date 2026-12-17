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
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"go/token"
	"io/fs"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/OpenRAE/go-rae-gremlins/internal/configuration"
	"github.com/OpenRAE/go-rae-gremlins/internal/gomodule"
	"github.com/OpenRAE/go-rae-gremlins/internal/mutator"
	"github.com/OpenRAE/go-rae-gremlins/internal/report"
	"github.com/OpenRAE/go-rae-gremlins/internal/schemata"
)

const mutantIDDomainV1 = "gremlins-mutant-v1"

// mutantIdentity holds the immutable discovery metadata captured for a mutant
// before any worker can mutate the shared AST.
type mutantIdentity struct {
	edit       *report.EditText
	function   *string
	id         string
	moduleFile string
	physRange  report.Range
}

func computeMutantIdentity(
	mod gomodule.GoModule,
	pf *parsedFile,
	src []byte,
	reg *registry,
	node *NodeToken,
	mt mutator.Type,
	keepEditText bool,
) (mutantIdentity, error) {
	if mod.Name == "" {
		return mutantIdentity{}, errors.New("module path is empty")
	}
	modFile, err := moduleRelativePath(mod.CallingDir, pf.name)
	if err != nil {
		return mutantIdentity{}, err
	}

	tf := pf.set.File(node.TokPos)
	if tf == nil {
		return mutantIdentity{}, fmt.Errorf("%s: missing token file", modFile)
	}
	startOff := tf.Offset(node.TokPos)
	endOff := tf.Offset(node.TokEnd)
	if startOff < 0 || endOff < startOff || endOff > len(src) {
		return mutantIdentity{}, fmt.Errorf(
			"%s: invalid byte range [%d, %d) for %d-byte file",
			modFile, startOff, endOff, len(src),
		)
	}

	startPos := pf.set.PositionFor(node.TokPos, false)
	endPos := pf.set.PositionFor(node.TokEnd, false)
	physRange := report.Range{
		StartLine:   startPos.Line,
		StartColumn: startPos.Column,
		StartOffset: startOff,
		EndLine:     endPos.Line,
		EndColumn:   endPos.Column,
		EndOffset:   endOff,
	}

	var fn *string
	if node.owner != nil {
		if name := funcDeclName(node.owner); name != "" {
			fn = &name
		}
	}

	s, ok := reg.byType[mt]
	if !ok {
		return mutantIdentity{}, fmt.Errorf("%s: no spec for %s", modFile, mt)
	}
	rawEdit, ok := s.edit(node)
	if !ok {
		return mutantIdentity{}, fmt.Errorf("%s: spec %s returned no semantic edit", modFile, mt)
	}
	kind, to, values, replacement, err := canonicalEdit(rawEdit)
	if err != nil {
		return mutantIdentity{}, fmt.Errorf("%s: %s: %w", modFile, mt, err)
	}

	origSum := sha256.Sum256(src[startOff:endOff])
	origHex := hex.EncodeToString(origSum[:])

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	tuple := []any{
		mutantIDDomainV1,
		mod.Name,
		modFile,
		startOff,
		endOff,
		mt.String(),
		origHex,
		[]any{kind, to, values},
	}
	if err := enc.Encode(tuple); err != nil {
		return mutantIdentity{}, fmt.Errorf("encode mutant identity: %w", err)
	}
	idSum := sha256.Sum256(bytes.TrimSuffix(buf.Bytes(), []byte("\n")))
	id := mutantIDDomainV1 + ":" + hex.EncodeToString(idSum[:])

	var editText *report.EditText
	if keepEditText {
		editText = &report.EditText{
			Kind:        kind,
			Original:    string(src[startOff:endOff]),
			Replacement: replacement,
		}
	}

	return mutantIdentity{
		id:         id,
		moduleFile: modFile,
		function:   fn,
		physRange:  physRange,
		edit:       editText,
	}, nil
}

func moduleRelativePath(callingDir, fileName string) (string, error) {
	if fileName == "" || fileName == "." || !fs.ValidPath(fileName) {
		return "", fmt.Errorf("invalid source file path %q", fileName)
	}
	if callingDir == "" || callingDir == "." {
		return fileName, nil
	}
	if !filepath.IsLocal(callingDir) {
		return "", fmt.Errorf("calling directory %q escapes module root", callingDir)
	}
	rel := path.Join(filepath.ToSlash(callingDir), fileName)
	if rel == "" || rel == "." || !fs.ValidPath(rel) {
		return "", fmt.Errorf("module-relative path %q is invalid", rel)
	}

	return rel, nil
}

func emptyEditValues() []string {
	//nolint:revive // enforce-slice-style: encoding/json encodes a nil slice as null, and the identity tuple requires [].
	return make([]string, 0)
}

func canonicalEdit(ed schemata.Edit) (kind, to string, values []string, replacement string, err error) {
	switch ed.Kind {
	case schemata.ReplaceToken:
		to = ed.To.String()
		if ed.To == token.ILLEGAL || to == "" || len(ed.Values) > 0 {
			return "", "", nil, "", errors.New("invalid replace_token edit")
		}

		return report.EditReplaceToken, to, emptyEditValues(), to, nil

	case schemata.DoubleNegation:
		if ed.To != token.ILLEGAL || len(ed.Values) > 0 {
			return "", "", nil, "", errors.New("invalid double_negation edit")
		}

		return report.EditDoubleNegation, "", emptyEditValues(), "!!", nil

	case schemata.AddReturn:
		return canonicalAddReturnEdit(ed)

	default:
		return "", "", nil, "", fmt.Errorf("unknown edit kind %d", int(ed.Kind))
	}
}

func canonicalAddReturnEdit(ed schemata.Edit) (kind, to string, values []string, replacement string, err error) {
	if ed.To != token.ILLEGAL {
		return "", "", nil, "", errors.New("invalid add_return edit")
	}
	if len(ed.Values) == 0 {
		return report.EditAddReturn, "", emptyEditValues(), "return", nil
	}

	return report.EditAddReturn, "", slices.Clone(ed.Values), "return " + strings.Join(ed.Values, ", "), nil
}

func executionNotRun() report.Execution {
	return report.Execution{
		Method:        report.ExecutionNone,
		TestSelection: report.TestSelection{Mode: report.SelectionNotRun},
	}
}

func executionForRun(method string, elapsed time.Duration, run testRun) report.Execution {
	mode := report.SelectionWholeSuites
	if len(run.names) > 0 {
		mode = report.SelectionSelected
	}
	d := elapsed

	return report.Execution{
		Method:  method,
		Elapsed: &d,
		TestSelection: report.TestSelection{
			Mode:     mode,
			Packages: slices.Clone(run.pkgs),
			Tests:    slices.Clone(run.names),
		},
	}
}

func completedFromResult(r ExecutorResult) report.Completed {
	c := report.FromMutator(r.Mutant)
	if tm, ok := r.Mutant.(*mutant); ok {
		c.ID = tm.id.id
		c.ModuleFile = tm.id.moduleFile
		c.Range = tm.id.physRange
		if tm.id.function != nil {
			name := *tm.id.function
			c.Function = &name
		}
		if tm.id.edit != nil {
			ed := *tm.id.edit
			c.Edit = &ed
		}
	}
	c.Execution = normalizeExecution(r.Execution, r.Mutant)

	return c
}

func normalizeExecution(exec report.Execution, m mutator.Mutator) report.Execution {
	if exec.Method != "" {
		out := report.Execution{
			Method: exec.Method,
			TestSelection: report.TestSelection{
				Mode:     exec.TestSelection.Mode,
				Packages: slices.Clone(exec.TestSelection.Packages),
				Tests:    slices.Clone(exec.TestSelection.Tests),
			},
		}
		if exec.Elapsed != nil {
			d := *exec.Elapsed
			out.Elapsed = &d
		}

		return out
	}

	switch m.Status() {
	case mutator.NotCovered, mutator.Runnable, mutator.Skipped, mutator.Equivalent:
		return executionNotRun()
	case mutator.Lived, mutator.Killed, mutator.NotViable, mutator.TimedOut, mutator.MemoryError:
		return executionUnknown(m.TestsRun())
	default:
		return executionNotRun()
	}
}

func executionUnknown(testsRun []string) report.Execution {
	return report.Execution{
		Method: report.ExecutionNone,
		TestSelection: report.TestSelection{
			Mode:  report.SelectionUnknown,
			Tests: slices.Clone(testsRun),
		},
	}
}

func (mu *Engine) snapshotScope() report.Scope {
	scanDir := filepath.ToSlash(mu.module.CallingDir)
	if scanDir == "" {
		scanDir = "."
	}
	var enabledTypes []string
	for _, mt := range mutator.Types {
		if configuration.IsMutantTypeEnabled(mt) {
			enabledTypes = append(enabledTypes, mt.String())
		}
	}
	tags := strings.FieldsFunc(configuration.Get[string](configuration.UnleashTagsKey), func(r rune) bool {
		return r == ',' || r == ' '
	})
	var coverPkgs []string
	for _, item := range strings.Split(configuration.Get[string](configuration.UnleashCoverPkgKey), ",") {
		if trimmed := strings.TrimSpace(item); trimmed != "" {
			coverPkgs = append(coverPkgs, trimmed)
		}
	}

	return report.Scope{
		ScanDir:          scanDir,
		Diff:             configuration.Get[string](configuration.UnleashDiffRef),
		IncludeFiles:     mu.codeData.Targets.IncludeFiles(),
		IncludeFunctions: mu.codeData.Targets.IncludeFunctions(),
		ExcludeFiles:     slices.Clone(configuration.Get[[]string](configuration.UnleashExcludeFiles)),
		MutationTypes:    enabledTypes,
		Tags:             tags,
		CoverPackages:    coverPkgs,
		DryRun:           configuration.Get[bool](configuration.UnleashDryRunKey),
		Descartes:        configuration.Get[bool](configuration.UnleashDescartesKey),
		Integration:      configuration.Get[bool](configuration.UnleashIntegrationMode),
		Schemata:         configuration.Get[bool](configuration.UnleashSchemataKey),
		TestSelection:    configuration.Get[bool](configuration.UnleashTestSelectionKey),
		CrossPackage:     configuration.Get[bool](configuration.UnleashCrossPackageKey),
	}
}
