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

package configuration_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/OpenRAE/changeling/internal/configuration"
)

func TestFeatureParseScopedThresholdValid(t *testing.T) {
	testCases := []struct {
		raw  string
		want configuration.ScopedThreshold
	}{
		{
			raw: "example.com/app/payments=mutant-coverage:90",
			want: configuration.ScopedThreshold{
				Package: "example.com/app/payments",
				Metric:  configuration.ThresholdMetricMutantCoverage,
				Minimum: 90,
			},
		},
		{
			raw: "example.com/app/payments#Authorize=efficacy:95.5",
			want: configuration.ScopedThreshold{
				Package:  "example.com/app/payments",
				Function: "Authorize",
				Metric:   configuration.ThresholdMetricEfficacy,
				Minimum:  95.5,
			},
		},
		{
			raw: "example.com/app/v2#Box.Check=efficacy:0",
			want: configuration.ScopedThreshold{
				Package:  "example.com/app/v2",
				Function: "Box.Check",
				Metric:   configuration.ThresholdMetricEfficacy,
				Minimum:  0,
			},
		},
		{
			raw: "example.com/a_b-c/sub~v#init=mutant-coverage:100",
			want: configuration.ScopedThreshold{
				Package:  "example.com/a_b-c/sub~v",
				Function: "init",
				Metric:   configuration.ThresholdMetricMutantCoverage,
				Minimum:  100,
			},
		},
		{
			raw: "example.com/App#run=efficacy:75",
			want: configuration.ScopedThreshold{
				Package:  "example.com/App",
				Function: "run",
				Metric:   configuration.ThresholdMetricEfficacy,
				Minimum:  75,
			},
		},
		{
			raw: "example.com/app/a..b=efficacy:80",
			want: configuration.ScopedThreshold{
				Package: "example.com/app/a..b",
				Metric:  configuration.ThresholdMetricEfficacy,
				Minimum: 80,
			},
		},
		{
			raw: "example.com/app/tool++=mutant-coverage:90",
			want: configuration.ScopedThreshold{
				Package: "example.com/app/tool++",
				Metric:  configuration.ThresholdMetricMutantCoverage,
				Minimum: 90,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.raw, func(t *testing.T) {
			got, err := configuration.ParseScopedThreshold(tc.raw)
			if err != nil {
				t.Fatalf("ParseScopedThreshold(%q) error = %v, want nil", tc.raw, err)
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("ParseScopedThreshold(%q) mismatch (-want +got):\n%s", tc.raw, diff)
			}
		})
	}
}

func TestFeatureParseScopedThresholdRejectsInvalidRules(t *testing.T) {
	testCases := []struct {
		name string
		raw  string
	}{
		{name: "empty", raw: ""},
		{name: "leading space", raw: " example.com/a=efficacy:50"},
		{name: "trailing space", raw: "example.com/a=efficacy:50 "},
		{name: "inner space", raw: "example.com/a =efficacy:50"},
		{name: "tab", raw: "example.com/a\t=efficacy:50"},
		{name: "newline", raw: "example.com/a\n#F=efficacy:50"},
		{name: "escape control char", raw: "example.com/a\x1b=efficacy:50"},
		{name: "missing equals", raw: "example.com/a:efficacy:50"},
		{name: "extra equals", raw: "example.com/a=efficacy:50=extra"},
		{name: "missing colon", raw: "example.com/a=efficacy"},
		{name: "extra colon", raw: "example.com/a=efficacy:50:1"},
		{name: "unknown metric", raw: "example.com/a=score:50"},
		{name: "empty minimum", raw: "example.com/a=efficacy:"},
		{name: "non-numeric minimum", raw: "example.com/a=efficacy:abc"},
		{name: "NaN minimum", raw: "example.com/a=efficacy:NaN"},
		{name: "Inf minimum", raw: "example.com/a=efficacy:Inf"},
		{name: "negative Inf minimum", raw: "example.com/a=efficacy:-Inf"},
		{name: "negative minimum", raw: "example.com/a=efficacy:-1"},
		{name: "over 100 minimum", raw: "example.com/a=efficacy:100.1"},
		{name: "empty package", raw: "=efficacy:50"},
		{name: "empty package with func", raw: "#Run=efficacy:50"},
		{name: "empty func after hash", raw: "example.com/a#=efficacy:50"},
		{name: "extra hash", raw: "example.com/a#Box#Run=efficacy:50"},
		{name: "leading slash", raw: "/example.com/a=efficacy:50"},
		{name: "trailing slash", raw: "example.com/a/=efficacy:50"},
		{name: "double slash", raw: "example.com//a=efficacy:50"},
		{name: "backslash", raw: `example.com\a=efficacy:50`},
		{name: "dot element", raw: "./pkg=efficacy:50"},
		{name: "dotdot element", raw: "../pkg=efficacy:50"},
		{name: "recursion syntax", raw: "example.com/...=efficacy:50"},
		{name: "glob wildcard", raw: "example.com/*=efficacy:50"},
		{name: "regex anchor", raw: "^example.com/a$=efficacy:50"},
		{name: "leading dash", raw: "-example.com/a=efficacy:50"},
		{name: "trailing dot in elem", raw: "example.com./a=efficacy:50"},
		{name: "func starts with digit", raw: "example.com/a#1Run=efficacy:50"},
		{name: "func keyword", raw: "example.com/a#func=efficacy:50"},
		{name: "func regex", raw: "example.com/a#^Run$=efficacy:50"},
		{name: "func trailing dot", raw: "example.com/a#Box.=efficacy:50"},
		{name: "func leading dot", raw: "example.com/a#.Run=efficacy:50"},
		{name: "func extra dot", raw: "example.com/a#A.B.C=efficacy:50"},
		{name: "func pointer receiver", raw: "example.com/a#*Box.Run=efficacy:50"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := configuration.ParseScopedThreshold(tc.raw); err == nil {
				t.Fatalf("ParseScopedThreshold(%q) error = nil, want error", tc.raw)
			}
		})
	}
}

func TestFeatureParseScopedThresholdsDuplicatesAndCase(t *testing.T) {
	t.Run("allows different metrics and case-distinct names", func(t *testing.T) {
		rules, err := configuration.ParseScopedThresholds([]string{
			"example.com/app#Run=efficacy:90",
			"example.com/app#Run=mutant-coverage:80",
			"example.com/app#run=efficacy:70",
			"example.com/App#Run=efficacy:60",
		})
		if err != nil {
			t.Fatalf("ParseScopedThresholds() error = %v, want nil", err)
		}
		if len(rules) != 4 {
			t.Fatalf("len(rules) = %d, want 4", len(rules))
		}
	})

	t.Run("rejects duplicate package function metric", func(t *testing.T) {
		_, err := configuration.ParseScopedThresholds([]string{
			"example.com/app#Run=efficacy:90",
			"example.com/app#Run=efficacy:80",
		})
		if err == nil {
			t.Fatal("ParseScopedThresholds() error = nil, want duplicate error")
		}
		for _, sub := range []string{configuration.UnleashThresholdScopesKey, "item #1", "duplicate"} {
			if !strings.Contains(err.Error(), sub) {
				t.Errorf("error = %q, want substring %q", err.Error(), sub)
			}
		}
	})
}

func TestFeatureValidateScopedThresholdsFromYAML(t *testing.T) {
	t.Run("accepts valid rules", func(t *testing.T) {
		configuration.Reset()
		t.Cleanup(configuration.Reset)
		path := filepath.Join(t.TempDir(), ".changeling.yaml")
		yaml := "unleash:\n  threshold:\n    scopes:\n      - \"example.com/app#Run=efficacy:80\"\n"
		if err := os.WriteFile(path, []byte(yaml), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := configuration.Init([]string{path}); err != nil {
			t.Fatalf("Init() error = %v", err)
		}
		if err := configuration.Validate(); err != nil {
			t.Fatalf("Validate() error = %v, want nil", err)
		}
	})

	t.Run("rejects non-string YAML scalar item", func(t *testing.T) {
		configuration.Reset()
		t.Cleanup(configuration.Reset)
		path := filepath.Join(t.TempDir(), ".changeling.yaml")
		yaml := "unleash:\n  threshold:\n    scopes:\n      - 123\n"
		if err := os.WriteFile(path, []byte(yaml), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := configuration.Init([]string{path}); err != nil {
			t.Fatalf("Init() error = %v", err)
		}
		err := configuration.Validate()
		if err == nil {
			t.Fatal("Validate() error = nil, want error for non-string item")
		}
		if !strings.Contains(err.Error(), configuration.UnleashThresholdScopesKey) ||
			!strings.Contains(err.Error(), "item #0") {
			t.Errorf("error = %q, want key and item #0", err.Error())
		}
	})

	t.Run("rejects invalid rule via Validate", func(t *testing.T) {
		configuration.Reset()
		t.Cleanup(configuration.Reset)
		configuration.Set(configuration.UnleashThresholdScopesKey, []string{"bad-rule"})
		err := configuration.Validate()
		if err == nil {
			t.Fatal("Validate() error = nil, want error")
		}
		if !strings.Contains(err.Error(), configuration.UnleashThresholdScopesKey) ||
			!strings.Contains(err.Error(), "item #0") {
			t.Errorf("error = %q, want key and item #0", err.Error())
		}
	})
}
