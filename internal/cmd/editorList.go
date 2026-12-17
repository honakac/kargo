package cmd

import (
	"fmt"
	"strings"

	"github.com/honakac/kargo/internal/database"
	"github.com/spf13/cobra"
)

var editorListCmd = &cobra.Command{
	Use:   "list",
	Short: "Print list of editors",
	RunE: func(cmd *cobra.Command, args []string) error {
		db := cmd.Context().Value(dbCtxKey{}).(*database.DB)

		for _, editor := range db.Editors {
			fmt.Printf("ID:     \t%s\n", editor.ID)
			fmt.Printf("| Name: \t'%s'\n", editor.Name)
			fmt.Printf("| Alias:\t'%s'\n", editor.Alias)
			fmt.Printf("| Exec: \t'%s'\n", editor.Exec)
			fmt.Printf("| Args: \t['%s']\n", strings.Join(editor.Args, "', '"))
		}

		return nil
	},
}
