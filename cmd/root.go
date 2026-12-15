/*
Copyright © 2026 Pratyay360

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

// version is set at build time via ldflags (see .goreleaser.yaml).
// Defaults to "dev" for local builds.
var version = "dev"

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:     "forgit",
	Version: version,
	Short:   "A unified CLI for your git forges",
	Long: `forgit is a unified command-line client for GitHub, GitLab, Forgejo,
SourceHut and Bitbucket. With one config file (or environment variables) it
aggregates repositories, issues and pull requests from every forge you use,
and checks out pull requests from any of them into your local git repository.`,
	SilenceUsage: true,
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().
		String("config", "", "path to the forgit config file (default ~/.config/forgit/config.toml)")
}
