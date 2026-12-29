package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/honakac/kargo/internal/database"
	"github.com/spf13/cobra"
	"go.yaml.in/yaml/v3"
)

var exportCmd = &cobra.Command{
	Use:   "export <path to file>",
	Short: "Export database to file (support .json, .yaml, .toml)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		db := cmd.Context().Value(dbCtxKey{}).(*database.DB)

		method := strings.TrimPrefix(filepath.Ext(args[0]), ".")

		var out []byte
		var err error

		switch method {
		case "json":
			out, err = json.Marshal(db.DBFile)
		case "yaml":
			out, err = yaml.Marshal(db.DBFile)
		case "toml":
			out, err = toml.Marshal(db.DBFile)
		default:
			return fmt.Errorf("unknown method '%s'", method)
		}
		if err != nil {
			return err
		}

		if err := os.WriteFile(args[0], out, 0644); err != nil {
			return err
		}

		return nil
	},
}
