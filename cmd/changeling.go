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

// Package cmd implements the Changeling command-line interface.
package cmd

import (
	"context"
	"errors"
	"os"

	"github.com/MakeNowJust/heredoc"
	"github.com/spf13/cobra"

	"github.com/OpenRAE/changeling/cmd/internal/flags"
	"github.com/OpenRAE/changeling/internal/configuration"

	"github.com/OpenRAE/changeling/internal/log"
)

const paramConfigFile = "config"

// Execute initialises a new Cobra root command (changeling) with a custom version
// string used in the `-v` flag results.
func Execute(ctx context.Context, version string) error {
	rootCmd, err := newRootCmd(ctx, version)
	if err != nil {
		return err
	}

	return rootCmd.execute()
}

type changelingCmd struct {
	cmd *cobra.Command
}

func (gc changelingCmd) execute() error {
	var cfgFile string
	cobra.OnInitialize(func() {
		err := configuration.Init([]string{cfgFile})
		if err != nil {
			log.Errorf("initialization error: %s\n", err)
			os.Exit(1)
		}
	})
	gc.cmd.PersistentFlags().StringVar(&cfgFile, paramConfigFile, "", "override config file")

	return gc.cmd.Execute()
}

func newRootCmd(ctx context.Context, version string) (*changelingCmd, error) {
	if version == "" {
		return nil, errors.New("expected a version string")
	}

	cmd := &cobra.Command{
		Hidden:        true,
		SilenceUsage:  true,
		SilenceErrors: true,
		Use:           "changeling",
		Short:         shortExplainer(),
		Version:       version,
	}

	uc, err := newUnleashCmd(ctx)
	if err != nil {
		return nil, err

	}
	cmd.AddCommand(uc.cmd)

	if err := flags.SetPersistent(cmd, silentFlag()); err != nil {
		return nil, err
	}

	return &changelingCmd{
		cmd: cmd,
	}, nil
}

// silentFlag returns the persistent flag of the top-level silent key.
func silentFlag() *flags.Flag {
	return &flags.Flag{
		Name: "silent", CfgKey: configuration.ChangelingSilentKey, Shorthand: "s", DefaultV: false,
		Usage: "suppress output and run in silent mode",
	}
}

func shortExplainer() string {
	return heredoc.Doc(`
		Changeling is a mutation testing tool for Go.
	`)
}
