package services

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/forgen-team/punisher/internal/store"
)

// digFixture publishes one lecture for each of the first n lectures of the OS course.
func digFixture(t *testing.T, s *Service, user string, n int) (concepts, lectures []string) {
	t.Helper()
	course, err := s.Course(context.Background(), user, "area-os")
	if err != nil {
		t.Fatal(err)
	}
	db := s.Store.(interface{ DB() *sql.DB }).DB()
	for _, l := range course.Lectures[:n] {
		id := store.NewID()
		if _, err := db.Exec(`INSERT INTO lectures (id, concept_id, objective_ids, objective_key, depth, kind, status, title, content, requested_by)
			VALUES (?, ?, '[]', ?, 1, 'instant', 'published', ?, '{}', ?)`, id, l.ConceptID, "k:"+id, l.Name, user); err != nil {
			t.Fatal(err)
		}
		concepts, lectures = append(concepts, l.ConceptID), append(lectures, id)
	}
	return concepts, lectures
}

func digTo(t *testing.T, s *Service, user, parent, child, concept, anchor string) {
	t.Helper()
	s.linkDeeper(context.Background(), user, InstantRequest{ParentLectureID: parent, ParentAnchor: anchor}, InstantResponse{LectureID: child, ConceptID: concept})
}

func TestDigReturnAndResume(t *testing.T) {
	s, user := dbService(t)
	ctx := context.Background()
	c, l := digFixture(t, s, user, 5)
	if err := s.Store.UpdateProgress(ctx, user, l[0], "s2", 35); err != nil {
		t.Fatal(err)
	}
	if trail, err := s.CurrentTrail(ctx, user); err != nil || trail != nil {
		t.Fatalf("a lecture from the course has no trail: %+v %v", trail, err)
	}
	for i := 1; i < 5; i++ {
		digTo(t, s, user, l[i-1], l[i], c[i], "from-"+c[i-1])
	}
	trail, err := s.CurrentTrail(ctx, user) // never scrolled, still resumable
	if err != nil || trail == nil || len(trail.Steps) != 4 || trail.Here.LectureID != l[4] || trail.Steps[0].Number != 1 {
		t.Fatalf("resume = %+v %v", trail, err)
	}
	back, err := s.ReturnTo(ctx, user, l[4], l[3]) // one level
	if err != nil || back.Anchor != "from-"+c[3] || len(back.Visited) != 1 {
		t.Fatalf("one step = %+v %v", back, err)
	}
	if trail, err = s.LectureTrail(ctx, user, l[3]); err != nil || len(trail.Steps) != 3 {
		t.Fatalf("still digging after one step: %+v %v", trail, err)
	}
	back, err = s.ReturnTo(ctx, user, l[3], l[0]) // all the way
	if err != nil || back.Anchor != "from-"+c[0] || len(back.Visited) != 3 {
		t.Fatalf("to the start = %+v %v", back, err)
	}
	if _, err := s.ReturnTo(ctx, user, l[3], l[0]); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("already returned: %v", err)
	}
	if trail, err = s.LectureTrail(ctx, user, l[3]); err != nil || trail != nil {
		t.Fatalf("closed trail = %+v %v", trail, err)
	}
	digTo(t, s, user, l[0], l[1], c[1], "new-spot") // the same way again, from a new spot
	if trail, err = s.LectureTrail(ctx, user, l[1]); err != nil || trail == nil || trail.Steps[0].Anchor != "new-spot" {
		t.Fatalf("dig again = %+v %v", trail, err)
	}
	digTo(t, s, user, l[1], l[0], c[0], "x") // opening a lecture already on the trail goes back to it
	if trail, err = s.LectureTrail(ctx, user, l[0]); err != nil || trail != nil {
		t.Fatalf("back at the start = %+v %v", trail, err)
	}
}

func TestHistoryByCourseKeepsTheTree(t *testing.T) {
	s, user := dbService(t)
	ctx := context.Background()
	if list, err := s.HistoryByCourse(ctx, user); err != nil || len(list) != 0 {
		t.Fatalf("fresh history = %+v %v", list, err)
	}
	c, l := digFixture(t, s, user, 4)
	if err := s.Store.UpdateProgress(ctx, user, l[0], "s2", 35); err != nil {
		t.Fatal(err)
	}
	digTo(t, s, user, l[0], l[1], c[1], "a")
	digTo(t, s, user, l[1], l[2], c[2], "b")
	digTo(t, s, user, l[0], l[3], c[3], "d")
	if _, err := s.ReturnTo(ctx, user, l[3], l[0]); err != nil {
		t.Fatal(err)
	}
	list, err := s.HistoryByCourse(ctx, user)
	if err != nil || len(list) != 1 || list[0].ID != "area-os" {
		t.Fatalf("history = %+v %v", list, err)
	}
	first := list[0].Lectures[0]
	if first.ConceptID != c[0] || len(first.Children) != 2 || first.Children[0].Children[0].ConceptID != c[2] || list[0].OnlyDug {
		t.Fatalf("tree = %+v", first)
	}
	rec, err := s.ConceptRecord(ctx, user, c[0])
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]int{}
	for _, e := range rec.Events {
		kinds[e.Kind]++
	}
	if kinds["started"] != 1 || kinds["dug"] != 3 || kinds["returned"] != 1 || rec.CourseID != "area-os" {
		t.Fatalf("record = %+v", rec.Events)
	}
	if _, err := s.ConceptRecord(ctx, user, "net.tcp"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("never read: %v", err)
	}
}

func TestCourseTasks(t *testing.T) {
	s, user := dbService(t)
	ctx := context.Background()
	list, err := s.Courses(ctx, user)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range list { // one task per level of every built-in course
		d, err := s.Course(ctx, user, c.ID)
		if err != nil {
			t.Fatal(err)
		}
		levels := map[int]bool{}
		for _, l := range d.Lectures {
			levels[l.Depth] = true
		}
		for _, task := range d.Tasks {
			if !levels[task.Depth] || len(task.Steps) < 3 || len(task.Done) == 0 {
				t.Errorf("%s: task %+v", c.ID, task.Task)
			}
			delete(levels, task.Depth)
		}
		if len(levels) > 0 {
			t.Errorf("%s: no task for levels %v", c.ID, levels)
		}
	}
	if err := s.SaveCourseTask(ctx, user, "area-os", "basics", " strace로 확인 ", true); err != nil {
		t.Fatal(err)
	}
	d, err := s.Course(ctx, user, "area-os")
	if err != nil || d.Tasks[0].DoneAt == nil || d.Tasks[0].Note != "strace로 확인" {
		t.Fatalf("saved = %+v %v", d.Tasks, err)
	}
	if err := s.SaveCourseTask(ctx, user, "area-os", "nope", "", true); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("unknown task: %v", err)
	}
}

// A finished lecture that left objectives for another one must not be what the
// course opens next, or the learner never gets to the rest.
func TestCourseNeverReopensAFinishedLecture(t *testing.T) {
	s, user := dbService(t)
	ctx := context.Background()
	c, l := digFixture(t, s, user, 1)
	db := s.Store.(interface{ DB() *sql.DB }).DB()
	if _, err := db.Exec(`UPDATE lectures SET objective_ids = (SELECT json_array(id) FROM objectives WHERE concept_id = ? ORDER BY ordinal LIMIT 1) WHERE id = ?`, c[0], l[0]); err != nil {
		t.Fatal(err)
	}
	if err := s.Store.UpdateProgress(ctx, user, l[0], "s2", 90); err != nil {
		t.Fatal(err)
	}
	d, err := s.Course(ctx, user, "area-os")
	if err != nil || d.Lectures[0].LectureID != l[0] {
		t.Fatalf("still reading: %+v %v", d.Lectures[0], err)
	}
	if res, err := s.Store.CompleteLecture(ctx, user, l[0]); err != nil || res.ConceptState != "in_progress" {
		t.Fatalf("fixture: %+v %v", res, err)
	}
	if d, err = s.Course(ctx, user, "area-os"); err != nil || d.Lectures[0].State != "now" || d.Lectures[0].LectureID != "" {
		t.Fatalf("after finishing: %+v %v", d.Lectures[0], err)
	}
}
