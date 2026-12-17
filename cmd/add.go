package cmd

import (
	"fmt"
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

		i, editor := db.FindEditor(editorKeyword)
		if i == -1 {
			fmt.Fprintf(os.Stderr, "Editor not found by keyword '%s'\n", editorKeyword)
			os.Exit(1)
		}

		db.Projects = append(db.Projects, database.Project{
			ID:       cuid2.Generate(),
			EditorID: editor.ID,
			Name:     name,
			Path:     path,
			Alias:    alias,
		})

		return nil
	},
}
