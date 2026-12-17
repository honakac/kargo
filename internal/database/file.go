package database

import (
	"encoding/json"
	"errors"
	"os"
)

func (db *DB) Read() error {
	data, err := os.ReadFile(db.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		} else {
			return err
		}
	}

	return json.Unmarshal(data, &db.DBFile)
}

func (db *DB) Write() error {
	data, err := json.Marshal(db.DBFile)
	if err != nil {
		return err
	}

	return os.WriteFile(db.path, data, 0655)
}
