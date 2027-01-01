package services

import (
	"context"
	"errors"
	"testing"

	"github.com/forgen-team/punisher/internal/curriculum"
	"github.com/forgen-team/punisher/internal/learning"
	"github.com/forgen-team/punisher/internal/store"
)

func courseByID(t *testing.T, list []CourseSummary, id string) CourseSummary {
	t.Helper()
	for _, c := range list {
		if c.ID == id {
			return c
		}
	}
	t.Fatalf("course %s missing", id)
	return CourseSummary{}
}

// TestCoursesOneAtATime: a new learner has no current course; choosing one makes
// Today recommend only its lectures, in order, and progress follows completion.
func TestCoursesOneAtATime(t *testing.T) {
	s, user := dbService(t)
	ctx := context.Background()
	list, err := s.Courses(ctx, user)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != len(curriculum.Areas) {
		t.Fatalf("%d courses, want one per area (%d)", len(list), len(curriculum.Areas))
	}
	for _, c := range list {
		if c.Current || c.Total == 0 || c.Outcome == "" || c.Next == nil || c.Next.Number != 1 {
			t.Fatalf("fresh course = %+v", c)
		}
	}
	if err := s.SelectCourse(ctx, user, "area-ai-llm"); err != nil {
		t.Fatal(err)
	}
	course, err := s.Course(ctx, user, "area-ai-llm")
	if err != nil || !course.Current || course.Total != len(course.Lectures) {
		t.Fatalf("course = %+v (%v)", course.CourseSummary, err)
	}
	today, err := s.Today(ctx, user, 3)
	if err != nil {
		t.Fatal(err)
	}
	for i, r := range today.Items {
		if r.Kind != learning.RecCourse || r.ConceptID != course.Lectures[i].ConceptID {
			t.Fatalf("today[%d] = %s %s, want %s", i, r.Kind, r.ConceptID, course.Lectures[i].ConceptID)
		}
	}
	first := course.Lectures[0].ConceptID
	if _, err := s.Store.SetConceptState(ctx, user, first, learning.Known); err != nil {
		t.Fatal(err)
	}
	course, err = s.Course(ctx, user, "area-ai-llm")
	if err != nil || course.Done != 1 || course.Lectures[0].State != courseDone || course.Next.Number != 2 || course.Lectures[1].State != courseNow {
		t.Fatalf("after lecture 1 = %+v next %+v (%v)", course.CourseSummary, course.Next, err)
	}
	if err := s.SelectCourse(ctx, user, "area-nope"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("unknown course: %v", err)
	}
}

// TestNewChapterKeepsCurrentCourse: a chapter the user makes is its own course
// and does not replace the current one until they choose it.
func TestNewChapterKeepsCurrentCourse(t *testing.T) {
	s, user := dbService(t)
	ctx := context.Background()
	if err := s.SelectCourse(ctx, user, "area-os"); err != nil {
		t.Fatal(err)
	}
	before, err := s.Course(ctx, user, "area-os")
	if err != nil {
		t.Fatal(err)
	}
	id := "chapter-" + openTestChapter(t, s, user, firstConceptWithObjectives(t, s))
	list, err := s.Courses(ctx, user)
	if err != nil {
		t.Fatal(err)
	}
	mine, osCourse := courseByID(t, list, id), courseByID(t, list, "area-os")
	if mine.Current || mine.Total != 6 || !osCourse.Current || osCourse.Total != before.Total {
		t.Fatalf("mine = %+v, os = %+v (before %d)", mine, osCourse, before.Total)
	}
	if err := s.SelectCourse(ctx, user, id); err != nil {
		t.Fatal(err)
	}
	if list, err = s.Courses(ctx, user); err != nil || !courseByID(t, list, id).Current || courseByID(t, list, "area-os").Current {
		t.Fatalf("after switching: %+v (%v)", list, err)
	}
	other, err := s.Courses(ctx, "someone-else")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range other {
		if c.ID == id || c.Current {
			t.Fatalf("another user sees %+v", c)
		}
	}
}

// TestStartedLearnerGetsACourse: someone who studied before courses existed
// continues in the area they studied most.
func TestStartedLearnerGetsACourse(t *testing.T) {
	s, user := dbService(t)
	ctx := context.Background()
	for _, id := range []string{"db.index", "ai.sampling", "ai.prompting"} {
		if _, err := s.Store.SetConceptState(ctx, user, id, learning.InProgress); err != nil {
			t.Fatal(err)
		}
	}
	list, err := s.Courses(ctx, user)
	if err != nil || !courseByID(t, list, "area-ai-llm").Current {
		t.Fatalf("courses = %+v (%v)", list, err)
	}
}
