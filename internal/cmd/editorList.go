package cmd

import (
	"github.com/honakac/kargo/internal/database"
	"github.com/spf13/cobra"
)

var editorListCmd = &cobra.Command{
	Use:     "list",
	Short:   "Print list of editors",
	Aliases: []string{"ls"},
	RunE: func(cmd *cobra.Command, args []string) error {
		db := cmd.Context().Value(dbCtxKey{}).(*database.DB)

		for k, editor := range db.Editors {
			PrintEditor(k, editor)
		}

		return nil
	},
}
