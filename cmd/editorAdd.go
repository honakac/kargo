package cmd

import (
	"os"

	"github.com/honakac/kargo/internal/database"
	"github.com/nrednav/cuid2"
	"github.com/spf13/cobra"
)

var editorAddCmd = &cobra.Command{
	Use:   "add <alias> <name> <executable path>",
	Short: "Add editor",
	Args:  cobra.ExactArgs(3),
	RunE: func(cmd *cobra.Command, _args []string) error {
		db := cmd.Context().Value(dbCtxKey{}).(*database.DB)

		alias := _args[0]
		name := _args[1]
		exec := _args[2]
		if _, err := os.Stat(exec); os.IsNotExist(err) {
			return err
		}

		args, err := cmd.Flags().GetStringArray("arg")
		if err != nil {
			return err
		}

		db.Editors = append(db.Editors, database.Editor{
			ID:    cuid2.Generate(),
			Name:  name,
			Exec:  exec,
			Args:  args,
			Alias: alias,
		})

		return nil
	},
}

func init() {
	editorAddCmd.Flags().StringArrayP("arg", "a", []string{"{PROJECT_PATH}"}, "Argument for editor executable")
}
