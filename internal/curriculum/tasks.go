package curriculum

import (
	"fmt"
	"io/fs"

	"gopkg.in/yaml.v3"
)

// Task is a practical task at the end of a course level: something to do on a
// real machine or codebase, with a way to tell it is finished.
type Task struct {
	// Key is stable; the user's notes are stored under it.
	Key string `yaml:"key" json:"key"`
	// Depth is the course level the task closes (0 = the whole course).
	Depth     int      `yaml:"depth" json:"depth"`
	Title     string   `yaml:"title" json:"title"`
	Situation string   `yaml:"situation" json:"situation"`
	Steps     []string `yaml:"steps" json:"steps"`
	// Done: how the learner knows the task is finished.
	Done []string `yaml:"done" json:"done"`
}

// Tasks are the built-in courses' tasks: locale → area → tasks by level.
type Tasks map[string]map[string][]Task

// LoadTasks reads tasks/<locale>.yaml.
func LoadTasks(fsys fs.FS) (Tasks, error) {
	out := Tasks{}
	for _, locale := range []string{"ko", "en"} {
		raw, err := fs.ReadFile(fsys, "tasks/"+locale+".yaml")
		if err != nil {
			return nil, fmt.Errorf("read tasks: %w", err)
		}
		byArea := map[string][]Task{}
		if err := yaml.Unmarshal(raw, &byArea); err != nil {
			return nil, fmt.Errorf("parse tasks %s: %w", locale, err)
		}
		out[locale] = byArea
	}
	return out, nil
}

// Of returns an area's tasks in the locale (Korean when it has no translation).
func (t Tasks) Of(area, locale string) []Task {
	if list := t[locale][area]; len(list) > 0 {
		return list
	}
	return t["ko"][area]
}
