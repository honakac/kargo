package cmd

import (
	"fmt"
	"reflect"

	"github.com/honakac/kargo/internal/database"
	"github.com/spf13/cobra"
)

var editorEditCmd = &cobra.Command{
	Use:   "edit <keyword>",
	Short: "Edit information about editor",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		db := cmd.Context().Value(dbCtxKey{}).(*database.DB)

		keyword := args[0]

		k, e, err := db.FindEditor(keyword)
		if err != nil {
			return err
		}

		if s, _ := cmd.Flags().GetString("name"); s != "" {
			e.Name = s
		}
		if s, _ := cmd.Flags().GetString("alias"); s != "" {
			e.Alias = s
		}
		if s, _ := cmd.Flags().GetString("exec"); s != "" {
			e.Exec = s
		}
		if cargs, _ := cmd.Flags().GetStringArray("arg"); len(cargs) > 0 {
			e.Args = cargs
		}

		if reflect.DeepEqual(db.Editors[k], e) {
			fmt.Println("Without changes")
		}

		db.Editors[k] = e

		return nil
	},
}

func init() {
	editorEditCmd.Flags().StringP("name", "n", "", "Name of editor")
	editorEditCmd.Flags().StringP("exec", "p", "", "Path to the executable")
	editorEditCmd.Flags().StringP("alias", "A", "", "Alias of editor")

	editorEditCmd.Flags().StringArrayP("arg", "a", []string{}, "Argument for editor executable")
}
