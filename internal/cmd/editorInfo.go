package cmd

import (
	"fmt"
	"strings"

	"github.com/honakac/kargo/internal/database"
	"github.com/spf13/cobra"
)

func PrintEditor(k string, e database.Editor) {
	fmt.Printf("ID:     \t%s\n", k)
	fmt.Printf("| Name: \t'%s'\n", e.Name)
	fmt.Printf("| Alias:\t'%s'\n", e.Alias)
	fmt.Printf("| Exec: \t'%s'\n", e.Exec)
	fmt.Printf("| Args: \t['%s']\n", strings.Join(e.Args, "', '"))
}

var editorInfoCmd = &cobra.Command{
	Use:   "info <keyword>",
	Short: "Show information about editor",
	Args:  cobra.ExactArgs(1),
	Aliases: []string{"get"},
	RunE: func(cmd *cobra.Command, args []string) error {
		db := cmd.Context().Value(dbCtxKey{}).(*database.DB)

		keyword := args[0]

		k, e, err := db.FindEditor(keyword)
		if err != nil {
			return err
		}

		PrintEditor(k, e)

		return nil
	},
}
