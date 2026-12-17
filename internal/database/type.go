package database

type Editor struct {
	ID    string   `json:"id"`
	Alias string   `json:"Alias"`
	Name  string   `json:"name"`
	Exec  string   `json:"exec"`
	Args  []string `json:"args"`
}
type Project struct {
	ID       string `json:"id"`
	Alias    string `json:"Alias"`
	EditorID string `json:"editor_id"`
	Name     string `json:"name"`
	Path     string `json:"path"`
}

type DBFile struct {
	Editors  []Editor  `json:"editors"`
	Projects []Project `json:"projects"`
}

type DB struct {
	DBFile
	path string
}

func NewDB(path string) *DB {
	return &DB{
		path:     path,
		Editors:  make([]Editor, 0),
		Projects: make([]Project, 0),
	}
}

func ReadDB(path string) (*DB, error) {
	db := NewDB(path)

	return db, db.Read()
}
