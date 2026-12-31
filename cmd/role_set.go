// Copyright 2026 The k8shell Authors.
// SPDX-License-Identifier: AGPL-3.0-only

package cmd

import (
	"fmt"
	"strings"

	k8shell "github.com/k8shell-io/k8shell-go"
	"github.com/spf13/cobra"
)

var (
	roleSetOrg         string
	roleSetDescription string
)

var roleSetCmd = &cobra.Command{
	Use:   "set <name> --org <org> [flags]",
	Short: "Update fields on a role",
	Long:  "Update a role's description. Which blueprints a role grants is set in the blueprints' own roles.",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, err := cfg.ActiveContext()
		if err != nil {
			return err
		}

		name := args[0]
		c := newClient(ctx)
		var updated []string

		if cmd.Flags().Changed("description") {
			req := k8shell.RoleUpdateRequest{Description: &roleSetDescription}
			if _, err := c.UpdateRole(cmd.Context(), roleSetOrg, name, req); err != nil {
				return err
			}
			updated = append(updated, "description")
		}
		if len(updated) == 0 {
			return fmt.Errorf("specify a field to update (--description)")
		}

		if printer.IsJSON() {
			return printer.JSON(map[string]any{"name": name, "updated": updated})
		}

		printer.Println(fmt.Sprintf("%s: updated %s", name, strings.Join(updated, ", ")))
		return nil
	},
}

func init() {
	roleSetCmd.Flags().StringVar(&roleSetOrg, "org", "", "organization the role is scoped to (required)")
	roleSetCmd.Flags().StringVar(&roleSetDescription, "description", "", "role description")
	_ = roleSetCmd.MarkFlagRequired("org")
}
