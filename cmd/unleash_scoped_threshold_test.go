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
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/OpenRAE/changeling/internal/configuration"
)

func TestFeatureThresholdScopeFlagBindingAndPrecedence(t *testing.T) {
	const reservedRule = "example.com/CON=efficacy:80"
	t.Run("repeatable flag binds exact slice to viper", func(t *testing.T) {
		initIsolatedConfiguration(t, "")
		uc, err := newUnleashCmd(context.Background())
		if err != nil {
			t.Fatalf("newUnleashCmd() error = %v", err)
		}
		args := []string{
			"--" + paramThresholdScope, "example.com/app/pay=mutant-coverage:90",
			"--" + paramThresholdScope, "example.com/app/pay#Charge=efficacy:95",
		}
		if err := uc.cmd.Flags().Parse(args); err != nil {
			t.Fatalf("Flags().Parse() error = %v", err)
		}
		want := []string{
			"example.com/app/pay=mutant-coverage:90",
			"example.com/app/pay#Charge=efficacy:95",
		}
		if diff := cmp.Diff(want, configuration.Get[[]string](configuration.UnleashThresholdScopesKey)); diff != "" {
			t.Errorf("viper value mismatch (-want +got):\n%s", diff)
		}
		if err := configuration.Validate(); err != nil {
			t.Fatalf("Validate() error = %v, want nil", err)
		}
		if err := checkScopedThresholdPackages(uc.cmd); err != nil {
			t.Fatalf("checkScopedThresholdPackages() error = %v, want nil", err)
		}
	})

	t.Run("accepts valid Go import paths with inner dots and plus signs", func(t *testing.T) {
		initIsolatedConfiguration(t, "")
		uc, err := newUnleashCmd(context.Background())
		if err != nil {
			t.Fatalf("newUnleashCmd() error = %v", err)
		}
		err = uc.cmd.Flags().Parse([]string{
			"--" + paramThresholdScope, "example.com/app/a..b=efficacy:80",
			"--" + paramThresholdScope, "example.com/app/tool++=mutant-coverage:90",
		})
		if err != nil {
			t.Fatalf("Flags().Parse() error = %v", err)
		}
		if err := configuration.Validate(); err != nil {
			t.Fatalf("Validate() error = %v, want nil", err)
		}
		if err := checkScopedThresholdPackages(uc.cmd); err != nil {
			t.Fatalf("checkScopedThresholdPackages() error = %v, want nil", err)
		}
	})

	t.Run("environment replaces YAML list", func(t *testing.T) {
		yaml := "unleash:\n  threshold:\n    scopes:\n      - \"example.com/from/yaml=efficacy:80\"\n"
		initIsolatedConfiguration(t, yaml)
		t.Setenv(
			"CHANGELING_UNLEASH_THRESHOLD_SCOPES",
			"example.com/from/env=mutant-coverage:70 example.com/from/env#Run=efficacy:85",
		)
		uc, err := newUnleashCmd(context.Background())
		if err != nil {
			t.Fatalf("newUnleashCmd() error = %v", err)
		}
		want := []string{
			"example.com/from/env=mutant-coverage:70",
			"example.com/from/env#Run=efficacy:85",
		}
		if diff := cmp.Diff(want, configuration.Get[[]string](configuration.UnleashThresholdScopesKey)); diff != "" {
			t.Errorf("env value mismatch (-want +got):\n%s", diff)
		}
		if err := configuration.Validate(); err != nil {
			t.Fatalf("Validate() error = %v, want nil", err)
		}
		if err := checkScopedThresholdPackages(uc.cmd); err != nil {
			t.Fatalf("checkScopedThresholdPackages() error = %v, want nil", err)
		}
	})

	t.Run("rejects Windows reserved import path before execution", func(t *testing.T) {
		initIsolatedConfiguration(t, "")
		uc, err := newUnleashCmd(context.Background())
		if err != nil {
			t.Fatalf("newUnleashCmd() error = %v", err)
		}
		err = uc.cmd.Flags().Parse([]string{
			"--" + paramThresholdScope, reservedRule,
		})
		if err != nil {
			t.Fatalf("Flags().Parse() error = %v", err)
		}
		err = checkScopedThresholdPackages(uc.cmd)
		if err == nil {
			t.Fatal("checkScopedThresholdPackages() error = nil, want Windows reserved name error")
		}
		if !strings.Contains(err.Error(), configuration.UnleashThresholdScopesKey) ||
			!strings.Contains(err.Error(), "item #0") {
			t.Errorf("error = %q, want key and item #0", err.Error())
		}
	})

	t.Run(
		"CLI flag replaces env and YAML and runUnleash rejects invalid package before module lookup",
		func(t *testing.T) {
			yaml := "unleash:\n  threshold:\n    scopes:\n      - \"example.com/from/yaml=efficacy:80\"\n"
			initIsolatedConfiguration(t, yaml)
			t.Setenv("CHANGELING_UNLEASH_THRESHOLD_SCOPES", "example.com/from/env=efficacy:70")
			uc, err := newUnleashCmd(context.Background())
			if err != nil {
				t.Fatalf("newUnleashCmd() error = %v", err)
			}
			err = uc.cmd.Flags().Parse([]string{
				"--" + paramThresholdScope, reservedRule,
			})
			if err != nil {
				t.Fatalf("Flags().Parse() error = %v", err)
			}
			want := []string{reservedRule}
			got := stringArraySetting(uc.cmd, paramThresholdScope, configuration.UnleashThresholdScopesKey)
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("flag precedence mismatch (-want +got):\n%s", diff)
			}
			err = uc.cmd.RunE(uc.cmd, []string{t.TempDir()})
			if err == nil {
				t.Fatal("RunE() error = nil, want invalid package path error before go.mod lookup")
			}
			if !strings.Contains(err.Error(), configuration.UnleashThresholdScopesKey) {
				t.Errorf("error = %q, want key %q (not go.mod error)", err.Error(), configuration.UnleashThresholdScopesKey)
			}
		})
}
