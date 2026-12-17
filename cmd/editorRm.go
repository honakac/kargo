package cmd

import (
	"fmt"
	"os"
	"slices"

	"github.com/honakac/kargo/internal/database"
	"github.com/spf13/cobra"
)

var editorRmCmd = &cobra.Command{
	Use:   "rm <keyword>",
	Short: "Remove editor",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		db := cmd.Context().Value(dbCtxKey{}).(*database.DB)

		i, _ := db.FindEditor(args[0])
		if i == -1 {
			fmt.Fprintf(os.Stderr, "Editor not found by keyword '%s'\n", args[0])
			os.Exit(1)
		}

		db.Editors = slices.Delete(db.Editors, i, i+1)

		return nil
	},
}
