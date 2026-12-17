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
	"errors"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/OpenRAE/go-rae-gremlins/internal/configuration"
)

func TestFeatureUnleashRegistersOutputFormatFlags(t *testing.T) {
	c, err := newUnleashCmd(context.Background())
	if err != nil {
		t.Fatalf("newUnleashCmd() error = %v, want nil", err)
	}
	testCases := []struct {
		name     string
		wantType string
		wantDef  string
	}{
		{name: "output-format", wantType: stringType, wantDef: configuration.OutputFormatJSON},
		{name: "output_format", wantType: stringType, wantDef: configuration.OutputFormatJSON},
		{name: "output.format", wantType: stringType, wantDef: configuration.OutputFormatJSON},
		{name: "output-edit-text", wantType: boolType, wantDef: falseValue},
		{name: "output_edit_text", wantType: boolType, wantDef: falseValue},
		{name: "output.edit.text", wantType: boolType, wantDef: falseValue},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			f := c.cmd.Flags().Lookup(tc.name)
			if f == nil {
				t.Fatalf("flags.Lookup(%q) = nil, want registered flag", tc.name)
			}
			if got := f.Value.Type(); got != tc.wantType {
				t.Errorf("flag %q type = %q, want %q", tc.name, got, tc.wantType)
			}
			if f.DefValue != tc.wantDef {
				t.Errorf("flag %q default = %q, want %q", tc.name, f.DefValue, tc.wantDef)
			}
		})
	}
}

func TestFeatureUnleashRejectsInvalidOutputFormatBeforeCoverage(t *testing.T) {
	testCases := map[string]struct {
		env     map[string]string
		config  string
		args    []string
		wantKey string
	}{
		"unknown output-format flag": {
			args:    []string{"--output=out.json", "--output-format=xml"},
			wantKey: configuration.UnleashOutputFormatKey,
		},
		"json-v1 without output flag": {
			args:    []string{"--output-format=json-v1"},
			wantKey: configuration.UnleashOutputFormatKey,
		},
		"output-edit-text without output": {
			args:    []string{"--output-edit-text"},
			wantKey: configuration.UnleashOutputEditTextKey,
		},
		"output-edit-text with legacy json format": {
			args:    []string{"--output=out.json", "--output-edit-text"},
			wantKey: configuration.UnleashOutputEditTextKey,
		},
		"unknown output-format from environment": {
			env:     map[string]string{"GREMLINS_UNLEASH_OUTPUT": "out.json", "GREMLINS_UNLEASH_OUTPUT_FORMAT": "v2"},
			wantKey: configuration.UnleashOutputFormatKey,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			modDir, marker := writeInvalidTargetModule(t, tc.config)
			t.Chdir(modDir)
			initIsolatedConfiguration(t, tc.config)
			for k, v := range tc.env {
				t.Setenv(k, v)
			}

			c, err := newUnleashCmd(context.Background())
			if err != nil {
				t.Fatalf("newUnleashCmd() error = %v, want nil", err)
			}
			c.cmd.SetArgs(slices.Concat(tc.args, []string{modDir}))

			execErr := c.cmd.Execute()
			if execErr == nil {
				t.Fatal("Execute() error = nil, want validation error")
			}
			if !strings.Contains(execErr.Error(), `"`+tc.wantKey+`"`) {
				t.Errorf("Execute() error = %q, want key %q", execErr, tc.wantKey)
			}
			if _, statErr := os.Stat(marker); !errors.Is(statErr, os.ErrNotExist) {
				t.Errorf("coverage marker stat = %v, want not exist", statErr)
			}
		})
	}
}
