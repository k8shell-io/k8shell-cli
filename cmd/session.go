// Copyright 2026 The k8shell Authors.
// SPDX-License-Identifier: Apache-2.0

package cmd

import "github.com/spf13/cobra"

var sessionCmd = &cobra.Command{
	Use:     "session",
	Aliases: []string{"ses"},
	Short:   "Manage sessions",
}

func init() {
	sessionCmd.AddCommand(sessionListCmd)
}
