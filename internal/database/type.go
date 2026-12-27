package database

type Editor struct {
	Alias string   `json:"alias"`
	Name  string   `json:"name"`
	Exec  string   `json:"exec"`
	Args  []string `json:"args"`
}
type Project struct {
	Alias    string `json:"alias"`
	EditorID string `json:"editor_id"`
	Name     string `json:"name"`
	Path     string `json:"path"`
}

type DBFile struct {
	LatestProject string             `json:"latest_project"`
	Editors       map[string]Editor  `json:"editors"`
	Projects      map[string]Project `json:"projects"`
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
