package database

import (
	"fmt"
	"strings"
)

// Find first entry by keyword (ID, Alias, Name)
func (d *DB) FindEditor(keyword string) (string, Editor, error) {
	e, ok := d.Editors[keyword]
	if ok {
		return keyword, e, nil
	}

	for k, e := range d.Editors {
		if strings.EqualFold(e.Alias, keyword) || strings.EqualFold(e.Name, keyword) {
			return k, e, nil
		}
	}

	return "", Editor{}, fmt.Errorf("editor not found with keyword '%s'", keyword)
}

// Find first entry by keyword (ID, Alias, Name)
func (d *DB) FindProject(keyword string) (string, Project, error) {
	p, ok := d.Projects[keyword]
	if ok {
		return keyword, p, nil
	}

	for k, p := range d.Projects {
		if strings.EqualFold(p.Alias, keyword) || strings.EqualFold(p.Name, keyword) {
			return k, p, nil
		}
	}

	return "", Project{}, fmt.Errorf("project not found with keyword '%s'", keyword)
}
