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

package configuration

import (
	"strings"
	"testing"
)

const (
	envOutput          = "CHANGELING_UNLEASH_OUTPUT"
	envOutputFormat    = "CHANGELING_UNLEASH_OUTPUT_FORMAT"
	envOutputEditText  = "CHANGELING_UNLEASH_OUTPUT_EDIT_TEXT"
	testOutFile        = "out.json"
	flagOutputFile     = "--output=" + testOutFile
	flagOutputEditText = "--output-edit-text"
)

// TestFeatureValidateRejectsInvalidOutputFormatSettings checks that Validate
// rejects unknown output formats, invalid types, and incomplete option
// combinations across flags, configuration files, and environment variables.
func TestFeatureValidateRejectsInvalidOutputFormatSettings(t *testing.T) {
	testCases := []struct {
		env     map[string]string
		name    string
		config  string
		flags   []string
		wantKey string
	}{
		{
			name:    "unknown format from file",
			config:  "unleash:\n  output: out.json\n  output-format: xml\n",
			wantKey: UnleashOutputFormatKey,
		},
		{
			name:    "empty format from flag",
			flags:   []string{flagOutputFile, "--output-format="},
			wantKey: UnleashOutputFormatKey,
		},
		{
			name:    "unknown format from environment",
			env:     map[string]string{envOutput: testOutFile, envOutputFormat: "v1"},
			wantKey: UnleashOutputFormatKey,
		},
		{
			name:    "format list from file",
			config:  "unleash:\n  output: out.json\n  output-format: [json-v1]\n",
			wantKey: UnleashOutputFormatKey,
		},
		{
			name:    "edit text not a boolean from environment",
			env:     map[string]string{envOutput: testOutFile, envOutputFormat: OutputFormatJSONV1, envOutputEditText: badBool},
			wantKey: UnleashOutputEditTextKey,
		},
		{
			name:    "json-v1 without output path from flag",
			flags:   []string{"--output-format=json-v1"},
			wantKey: UnleashOutputFormatKey,
		},
		{
			name:    "json-v1 without output path from file",
			config:  "unleash:\n  output-format: json-v1\n",
			wantKey: UnleashOutputFormatKey,
		},
		{
			name:    "json-v1 without output path from environment",
			env:     map[string]string{envOutputFormat: OutputFormatJSONV1},
			wantKey: UnleashOutputFormatKey,
		},
		{
			name:    "edit text without output path or format from flag",
			flags:   []string{flagOutputEditText},
			wantKey: UnleashOutputEditTextKey,
		},
		{
			name:    "edit text with legacy json format from flags",
			flags:   []string{flagOutputFile, flagOutputEditText},
			wantKey: UnleashOutputEditTextKey,
		},
		{
			name:    "edit text with json-v1 but empty output path from file",
			config:  "unleash:\n  output-format: json-v1\n  output-edit-text: true\n",
			wantKey: UnleashOutputEditTextKey,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			initIsolated(t, writeConfig(t, tc.config))
			for k, v := range tc.env {
				t.Setenv(k, v)
			}
			bindFlags(t, tc.flags)

			err := Validate()
			if err == nil {
				t.Fatal("Validate() error = nil, want an invalid-value error")
			}
			if !strings.Contains(err.Error(), `"`+tc.wantKey+`"`) {
				t.Errorf("Validate() error = %q, want it to name key %q", err, tc.wantKey)
			}
		})
	}
}

// TestFeatureValidateAcceptsOutputFormatSettings checks that Validate accepts
// the default settings and valid json-v1 combinations from any source.
func TestFeatureValidateAcceptsOutputFormatSettings(t *testing.T) {
	testCases := []struct {
		env    map[string]string
		name   string
		config string
		flags  []string
	}{
		{
			name:   "reference defaults from file",
			config: "unleash:\n  output: \"\"\n  output-format: json\n  output-edit-text: false\n",
		},
		{
			name:  "legacy json output from flag",
			flags: []string{flagOutputFile},
		},
		{
			name:  "json-v1 with output from flags",
			flags: []string{flagOutputFile, "--output-format=json-v1"},
		},
		{
			name:  "json-v1 with edit text across environment and flags",
			env:   map[string]string{envOutput: testOutFile, envOutputFormat: OutputFormatJSONV1},
			flags: []string{flagOutputEditText},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			initIsolated(t, writeConfig(t, tc.config))
			for k, v := range tc.env {
				t.Setenv(k, v)
			}
			bindFlags(t, tc.flags)

			if err := Validate(); err != nil {
				t.Errorf("Validate() error = %v, want nil", err)
			}
		})
	}
}
