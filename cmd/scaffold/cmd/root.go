// Package cmd defines the commands of the scaffold CLI.
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "scaffold",
		Short: "Code generation tool for ApexSudo backend services",
	}
	root.AddCommand(newDBCmd())

	return root
}

// Execute runs the command given in the process arguments.
func Execute() error {
	if err := newRootCmd().Execute(); err != nil {
		return fmt.Errorf("scaffold: %w", err)
	}

	return nil
}
