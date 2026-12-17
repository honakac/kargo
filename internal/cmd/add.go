package cmd

import (
	"os"

	"github.com/honakac/kargo/internal/database"
	"github.com/nrednav/cuid2"
	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add <editor keyword> <alias> <name> <path>",
	Short: "Add project",
	Args:  cobra.ExactArgs(4),
	RunE: func(cmd *cobra.Command, args []string) error {
		db := cmd.Context().Value(dbCtxKey{}).(*database.DB)

		editorKeyword := args[0]
		name := args[1]
		alias := args[2]
		path := args[3]

		if _, err := os.Stat(path); os.IsNotExist(err) {
			return err
		}

		k, _, err := db.FindEditor(editorKeyword)
		if err != nil {
			return err
		}

		db.Projects[cuid2.Generate()] = database.Project{
			EditorID: k,
			Name:     name,
			Path:     path,
			Alias:    alias,
		}

		return nil
	},
}
