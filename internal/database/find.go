package database

// Find first entry by keyword (ID, Alias, Name)
func (d *DB) FindEditor(keyword string) (int, Editor) {
	for i, e := range d.Editors {
		if e.ID == keyword || e.Alias == keyword || e.Name == keyword {
			return i, e
		}
	}

	return -1, Editor{}
}

// Find first entry by keyword (ID, Alias, Name)
func (d *DB) FindProject(keyword string) (int, Project) {
	for i, e := range d.Projects {
		if e.ID == keyword || e.Alias == keyword || e.Name == keyword {
			return i, e
		}
	}

	return -1, Project{}
}
