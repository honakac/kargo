package cmd

import (
	"fmt"

	"github.com/honakac/kargo/internal/database"
	"github.com/spf13/cobra"
)

var pathCmd = &cobra.Command{
	Use:   "path <project keyword>",
	Short: "Output the project path to stdout",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		db := cmd.Context().Value(dbCtxKey{}).(*database.DB)

		_, p, err := db.FindProject(args[0])
		if err != nil {
			return err
		}

		fmt.Printf("%s", p.Path)

		return nil
	},
}
