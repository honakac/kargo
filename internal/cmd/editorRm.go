package cmd

import (
	"github.com/honakac/kargo/internal/database"
	"github.com/spf13/cobra"
)

var editorRmCmd = &cobra.Command{
	Use:   "rm <keyword>",
	Short: "Remove editor",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		db := cmd.Context().Value(dbCtxKey{}).(*database.DB)

		k, _, err := db.FindEditor(args[0])
		if err == nil {
			return err
		}

		delete(db.Editors, k)

		return nil
	},
}
