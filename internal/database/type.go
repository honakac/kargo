package database

type Editor struct {
	Alias string   `json:"alias" yaml:"alias" toml:"alias"`
	Name  string   `json:"name" yaml:"name" toml:"name"`
	Exec  string   `json:"exec" yaml:"exec" toml:"exec"`
	Args  []string `json:"args" yaml:"args" toml:"args"`
}
type Project struct {
	Alias    string `json:"alias" yaml:"alias" toml:"alias"`
	EditorID string `json:"editor_id" yaml:"editor_id" toml:"editor_id"`
	Name     string `json:"name" yaml:"name" toml:"name"`
	Path     string `json:"path" yaml:"path" toml:"path"`
}

type DBFile struct {
	LatestProject string             `json:"latest_project" yaml:"latest_project" toml:"latest_project"`
	Editors       map[string]Editor  `json:"editors" yaml:"editors" toml:"editors"`
	Projects      map[string]Project `json:"projects" yaml:"projects" toml:"projects"`
}

type DB struct {
	DBFile
	path string
}

func NewDB(path string) *DB {
	return &DB{
		path:     path,
		Editors:  make(map[string]Editor, 0),
		Projects: make(map[string]Project, 0),
	}
}

func ReadDB(path string) (*DB, error) {
	db := NewDB(path)

	return db, db.Read()
}
