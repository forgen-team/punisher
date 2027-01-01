package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	seed "github.com/forgen-team/punisher/curriculum"
	"github.com/forgen-team/punisher/internal/chapter"
	"github.com/forgen-team/punisher/internal/curriculum"
	"github.com/forgen-team/punisher/internal/store"
)

// chapterTaskKey is the one task of a course the user made.
const chapterTaskKey = "final"

// CourseTask is a practical task at the end of a course level (실무 과제).
type CourseTask struct {
	curriculum.Task
	Note   string     `json:"note"`
	DoneAt *time.Time `json:"doneAt,omitempty"`
}

var courseTasks = sync.OnceValues(func() (curriculum.Tasks, error) { return curriculum.LoadTasks(seed.Tasks) })

func (s *Service) tasksOf(ctx context.Context, userID string, d courseDef, locale string) ([]CourseTask, error) {
	list, err := s.designedTasks(ctx, userID, d, locale)
	if err != nil || len(list) == 0 {
		return []CourseTask{}, err
	}
	states, err := s.Store.CourseTaskStates(ctx, userID, d.id)
	if err != nil {
		return nil, err
	}
	out := make([]CourseTask, 0, len(list))
	for _, t := range list {
		st := states[t.Key]
		out = append(out, CourseTask{Task: t, Note: st.Note, DoneAt: st.DoneAt})
	}
	return out, nil
}

func (s *Service) designedTasks(ctx context.Context, userID string, d courseDef, locale string) ([]curriculum.Task, error) {
	if d.kind == CourseArea {
		tasks, err := courseTasks()
		if err != nil {
			return nil, fmt.Errorf("course tasks: %w", err)
		}
		return tasks.Of(d.area, locale), nil
	}
	raw, err := s.Store.ChapterTask(ctx, userID, strings.TrimPrefix(d.id, CourseChapter+"-"))
	if err != nil {
		return nil, err
	}
	var t chapter.Task
	if err := json.Unmarshal(raw, &t); err != nil {
		return nil, fmt.Errorf("decode chapter task: %w", err)
	}
	if t.Title == "" {
		return nil, nil
	}
	return []curriculum.Task{{Key: chapterTaskKey, Title: t.Title, Situation: t.Situation, Steps: t.Steps, Done: t.Done}}, nil
}

// SaveCourseTask records what the user did with a task of a course.
func (s *Service) SaveCourseTask(ctx context.Context, userID, courseID, key, note string, done bool) error {
	course, err := s.Course(ctx, userID, courseID)
	if err != nil {
		return err
	}
	for _, t := range course.Tasks {
		if t.Key == key {
			return s.Store.SaveCourseTask(ctx, userID, courseID, key, strings.TrimSpace(note), done)
		}
	}
	return store.ErrNotFound
}
