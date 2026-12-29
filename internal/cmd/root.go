package cmd

import (
	"context"
	"os"
	"path/filepath"

	"github.com/honakac/kargo/internal/database"
	"github.com/spf13/cobra"
)

type dbCtxKey struct{}

const skipDBAnnotation = "skipDB"

var pathDB string

var rootCmd = &cobra.Command{
	Use:   "kargo",
	Short: "Minimalist CLI project manager in Go",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if cmd.Annotations[skipDBAnnotation] == "true" {
			return nil
		}

		db, err := database.ReadDB(pathDB)
		if err != nil {
			return err
		}

		ctx := context.WithValue(cmd.Context(), dbCtxKey{}, db)
		cmd.SetContext(ctx)

		return nil
	},
	PersistentPostRunE: func(cmd *cobra.Command, args []string) error {
		db := cmd.Context().Value(dbCtxKey{}).(*database.DB)

		return db.Write()
	},
}

func init() {
	homeDir, err := os.UserConfigDir()
	if err != nil {
		panic(err)
	}

	pathDB = filepath.Join(homeDir, "kargo.json")

	rootCmd.AddCommand(
		editorCmd,
		addCmd,
		listCmd,
		openCmd,
		reopenCmd,
		rmCmd,
		infoCmd,
		editCmd,
		pruneCmd,
		pathCmd,
		findCmd,
		exportCmd,
		importCmd,
	)
}

func Execute() error {
	return rootCmd.Execute()
}
