/*
 * Copyright 2022 The Gremlins Authors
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

// Package internal provides data structures for the Changeling JSON output format.
package internal

// OutputResult is the data structure for the Changeling file output format.
type OutputResult struct {
	GoModule          string       `json:"go_module"`
	Files             []OutputFile `json:"files"`
	TestEfficacy      float64      `json:"test_efficacy"`
	MutationsCoverage float64      `json:"mutations_coverage"`
	MutantsTotal      int          `json:"mutants_total"`
	MutantsKilled     int          `json:"mutants_killed"`
	MutantsLived      int          `json:"mutants_lived"`
	MutantsNotViable  int          `json:"mutants_not_viable"`
	MutantsNotCovered int          `json:"mutants_not_covered"`
	MutantsEquivalent int          `json:"mutants_equivalent"`
	ElapsedTime       float64      `json:"elapsed_time"`
	MutatorStatistics MutatorType  `json:"mutator_statistics"`
}

// OutputFile represents a single file in the OutputResult data structure.
type OutputFile struct {
	Filename  string     `json:"file_name"`
	Mutations []Mutation `json:"mutations"`
}

// Mutation represents a single mutation in the OutputResult data structure.
// EquivalentReason is the review reason of the annotation that marks the
// mutation as equivalent. It is absent when no annotation marks it.
// EndLine and EndColumn are the position after the rewritten source text. They
// are zero when the mutation has no end position.
type Mutation struct {
	Type             string `json:"type"`
	Status           string `json:"status"`
	EquivalentReason string `json:"equivalent_reason,omitempty"`
	Line             int    `json:"line"`
	Column           int    `json:"column"`
	EndLine          int    `json:"end_line"`
	EndColumn        int    `json:"end_column"`
}

// MutatorType contains the list of all supported mutator types.
type MutatorType struct {
	ArithmeticBase           int `json:"arithmetic_base,omitempty"`
	ConditionalsNegation     int `json:"conditionals_negation,omitempty"`
	ConditionalsBoundary     int `json:"conditionals_boundary,omitempty"`
	IncrementDecrement       int `json:"increment_decrement,omitempty"`
	InvertAssignments        int `json:"invert_assignments,omitempty"`
	InvertBitwise            int `json:"invert_bitwise,omitempty"`
	InvertBitwiseAssignments int `json:"invert_bitwise_assignments,omitempty"`
	InvertLogical            int `json:"invert_logical,omitempty"`
	InvertLoopCtrl           int `json:"invert_loop_ctrl,omitempty"`
	InvertNegatives          int `json:"invert_negatives,omitempty"`
	RemoveSelfAssignments    int `json:"remove_self_assignments,omitempty"`
	ExtremeVoid              int `json:"extreme_void,omitempty"`
	ExtremeZero              int `json:"extreme_zero,omitempty"`
	ExtremeConstant          int `json:"extreme_constant,omitempty"`
}

// V1Report is the top-level wire structure of the json-v1 report format.
type V1Report struct {
	GoModule       string       `json:"go_module"`
	Mutants        []V1Mutant   `json:"mutants"`
	Scope          V1Scope      `json:"scope"`
	Assessment     V1Assessment `json:"assessment"`
	SchemaVersion  int          `json:"schema_version"`
	ElapsedSeconds float64      `json:"elapsed_seconds"`
	Counts         V1Counts     `json:"counts"`
}

// V1Scope records the effective selection and requested execution modes of a run.
type V1Scope struct {
	ScanDir          string   `json:"scan_dir"`
	Diff             string   `json:"diff"`
	IncludeFiles     []string `json:"include_files"`
	IncludeFunctions []string `json:"include_functions"`
	ExcludeFiles     []string `json:"exclude_files"`
	MutationTypes    []string `json:"mutation_types"`
	Tags             []string `json:"tags"`
	CoverPackages    []string `json:"cover_packages"`
	DryRun           bool     `json:"dry_run"`
	Descartes        bool     `json:"descartes"`
	Integration      bool     `json:"integration"`
	Schemata         bool     `json:"schemata"`
	TestSelection    bool     `json:"test_selection"`
	CrossPackage     bool     `json:"cross_package"`
}

// V1Assessment records the threshold evaluation outcome and metrics of a run.
type V1Assessment struct {
	TestEfficacyPercent      *float64     `json:"test_efficacy_percent"`
	MutationsCoveragePercent *float64     `json:"mutations_coverage_percent"`
	State                    string       `json:"state"`
	Reason                   string       `json:"reason"`
	Thresholds               V1Thresholds `json:"thresholds"`
}

// V1Thresholds records the configured quality-gate percentages of a run.
type V1Thresholds struct {
	EfficacyPercent          float64 `json:"efficacy_percent"`
	MutationsCoveragePercent float64 `json:"mutations_coverage_percent"`
}

// V1Counts records explicit mutant counts for every Changeling status and their sum.
type V1Counts struct {
	Total       int `json:"total"`
	Killed      int `json:"killed"`
	Lived       int `json:"lived"`
	NotCovered  int `json:"not_covered"`
	TimedOut    int `json:"timed_out"`
	MemoryError int `json:"memory_error"`
	NotViable   int `json:"not_viable"`
	Skipped     int `json:"skipped"`
	Equivalent  int `json:"equivalent"`
	Runnable    int `json:"runnable"`
}

// V1Mutant is one mutant record in V1Report.
type V1Mutant struct {
	Function        *string         `json:"function"`
	ElapsedSeconds  *float64        `json:"elapsed_seconds"`
	Edit            *V1Edit         `json:"edit,omitempty"`
	ID              string          `json:"id"`
	Type            string          `json:"type"`
	File            string          `json:"file"`
	Status          string          `json:"status"`
	ExecutionMethod string          `json:"execution_method"`
	TestSelection   V1TestSelection `json:"test_selection"`
	Range           V1Range         `json:"range"`
}

// V1Range is the physical byte-based span of a mutant in its file.
type V1Range struct {
	StartLine   int `json:"start_line"`
	StartColumn int `json:"start_column"`
	StartOffset int `json:"start_offset"`
	EndLine     int `json:"end_line"`
	EndColumn   int `json:"end_column"`
	EndOffset   int `json:"end_offset"`
}

// V1TestSelection describes the package scope and known test names of an invocation.
type V1TestSelection struct {
	Mode     string   `json:"mode"`
	Packages []string `json:"packages"`
	Tests    []string `json:"tests"`
}

// V1Edit holds opt-in original range text and semantic replacement text.
type V1Edit struct {
	Kind        string `json:"kind"`
	Original    string `json:"original"`
	Replacement string `json:"replacement"`
}
