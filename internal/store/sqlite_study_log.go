package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/forgen-team/punisher/internal/learning"
)

// DigEdges are all lectures the user opened from another lecture, oldest first
// (generations still running or failed have no lecture yet and are skipped).
func (s *SQLiteStore) DigEdges(ctx context.Context, userID string) ([]learning.DigEdge, error) {
	out, err := collect(s.c().query(ctx, `
		SELECT id, parent_lecture_id, child, anchor, kind = 'regenerated', created_at, last_opened_at, closed_at FROM (
			SELECT k.id, k.parent_lecture_id, `+linkedChildSQL+` AS child, k.anchor, k.kind, k.created_at, k.last_opened_at, k.closed_at
			FROM lecture_links k WHERE k.user_id = $1)
		WHERE child IS NOT NULL AND child <> parent_lecture_id ORDER BY created_at, id`, userID), func(r rowScanner) (learning.DigEdge, error) {
		var e learning.DigEdge
		err := r.Scan(&e.ID, &e.ParentID, &e.ChildID, &e.Anchor, &e.Regenerated, ts(&e.FirstAt), ts(&e.LastAt), nts(&e.ClosedAt))
		return e, err
	})
	if err != nil {
		return nil, fmt.Errorf("dig edges: %w", err)
	}
	return out, nil
}

// CloseDigs marks links as returned from.
func (s *SQLiteStore) CloseDigs(ctx context.Context, userID string, edges []learning.DigEdge) error {
	ids := make([]int64, 0, len(edges))
	for _, e := range edges {
		ids = append(ids, e.ID)
	}
	raw, err := json.Marshal(ids)
	if err != nil {
		return fmt.Errorf("encode dig ids: %w", err)
	}
	if _, err := s.c().exec(ctx, `UPDATE lecture_links SET closed_at = NOW()
		WHERE user_id = $1 AND closed_at IS NULL AND id IN (SELECT value FROM json_each($2))`, userID, string(raw)); err != nil {
		return fmt.Errorf("close digs: %w", err)
	}
	return nil
}

// StudiedLecture is a lecture the user opened, with their progress.
type StudiedLecture struct {
	ID          string
	ConceptID   string
	ConceptName string
	Area        string
	Title       string
	Anchor      string
	Percent     int
	// StartedAt / LastSeenAt are nil when it was opened but never scrolled.
	StartedAt   *time.Time
	LastSeenAt  *time.Time
	CompletedAt *time.Time
	Dismissed   bool
}

// StudiedLectures are the lectures the user read, plus both ends of every dig
// (a lecture opened and left at once has no progress row yet).
func (s *SQLiteStore) StudiedLectures(ctx context.Context, userID string) ([]StudiedLecture, error) {
	out, err := collect(s.c().query(ctx, `
		SELECT l.id, l.concept_id, `+locName("c", userLocaleSQL("$1"))+`, c.area, l.title, COALESCE(p.anchor, ''), COALESCE(p.percent, 0),
			p.started_at, p.last_seen_at, p.completed_at, p.dismissed_at IS NOT NULL
		FROM lectures l
		JOIN concepts c ON c.id = l.concept_id
		LEFT JOIN user_lecture_progress p ON p.lecture_id = l.id AND p.user_id = $1
		WHERE (l.kind = 'library' OR l.requested_by = $1) AND (p.lecture_id IS NOT NULL OR l.id IN (
			SELECT k.parent_lecture_id FROM lecture_links k WHERE k.user_id = $1
			UNION SELECT `+linkedChildSQL+` FROM lecture_links k WHERE k.user_id = $1 AND k.kind = 'deeper'))
		ORDER BY l.created_at, l.id`, userID), func(r rowScanner) (StudiedLecture, error) {
		var l StudiedLecture
		err := r.Scan(&l.ID, &l.ConceptID, &l.ConceptName, &l.Area, &l.Title, &l.Anchor, &l.Percent,
			nts(&l.StartedAt), nts(&l.LastSeenAt), nts(&l.CompletedAt), &l.Dismissed)
		return l, err
	})
	if err != nil {
		return nil, fmt.Errorf("studied lectures: %w", err)
	}
	return out, nil
}

// Study event kinds.
const (
	EventQuestion = "question"
	EventNote     = "note"
	EventCheck    = "check"
)

// StudyEvent is a question, note or finished check made while studying a concept.
type StudyEvent struct {
	Kind      string
	ConceptID string
	LectureID string
	Anchor    string
	Text      string
	At        time.Time
	// Correct / Total: check results.
	Correct int
	Total   int
}

// StudyEvents are the user's questions (first of each thread), notes and
// finished checks, oldest first. conceptID "" = every concept.
func (s *SQLiteStore) StudyEvents(ctx context.Context, userID, conceptID string) ([]StudyEvent, error) {
	out, err := collect(s.c().query(ctx, `
		SELECT kind, concept_id, lecture_id, anchor, text, at, correct, total FROM (
			SELECT 'question' AS kind, COALESCE(l.concept_id, q.concept_id, '') AS concept_id, COALESCE(q.lecture_id, '') AS lecture_id,
				q.anchor, q.question AS text, q.created_at AS at, 0 AS correct, 0 AS total
			FROM lecture_questions q LEFT JOIN lectures l ON l.id = q.lecture_id
			WHERE q.user_id = $1 AND q.parent_id IS NULL AND q.kind = 'question'
			UNION ALL
			SELECT 'note', COALESCE(l.concept_id, n.concept_id, ''), COALESCE(n.lecture_id, ''), n.anchor,
				CASE WHEN n.body <> '' THEN n.body ELSE n.quote END, n.created_at, 0, 0
			FROM notes n LEFT JOIN lectures l ON l.id = n.lecture_id WHERE n.user_id = $1
			UNION ALL
			SELECT 'check', COALESCE(cs.concept_id, l.concept_id, ''), COALESCE(cs.lecture_id, ''), '', '', cs.finished_at,
				(SELECT COUNT(*) FROM json_each(cs.result, '$.items') e WHERE json_extract(e.value, '$.outcome') = 'unaided_correct'),
				COALESCE(json_array_length(cs.result, '$.items'), 0)
			FROM check_sessions cs LEFT JOIN lectures l ON l.id = cs.lecture_id
			WHERE cs.user_id = $1 AND cs.kind = 'check' AND cs.status = 'finished' AND cs.finished_at IS NOT NULL)
		WHERE concept_id <> '' AND ($2 = '' OR concept_id = $2) ORDER BY at`, userID, conceptID), func(r rowScanner) (StudyEvent, error) {
		var e StudyEvent
		err := r.Scan(&e.Kind, &e.ConceptID, &e.LectureID, &e.Anchor, &e.Text, ts(&e.At), &e.Correct, &e.Total)
		return e, err
	})
	if err != nil {
		return nil, fmt.Errorf("study events: %w", err)
	}
	return out, nil
}

// CourseTaskState is what the user did with one practical task.
type CourseTaskState struct {
	Note   string
	DoneAt *time.Time
}

// CourseTaskStates maps task key → state for one course.
func (s *SQLiteStore) CourseTaskStates(ctx context.Context, userID, courseID string) (map[string]CourseTaskState, error) {
	type row struct {
		key string
		CourseTaskState
	}
	list, err := collect(s.c().query(ctx, `SELECT task_key, note, done_at FROM user_course_tasks WHERE user_id = $1 AND course_id = $2`,
		userID, courseID), func(r rowScanner) (row, error) {
		var v row
		err := r.Scan(&v.key, &v.Note, nts(&v.DoneAt))
		return v, err
	})
	if err != nil {
		return nil, fmt.Errorf("course task states: %w", err)
	}
	out := make(map[string]CourseTaskState, len(list))
	for _, v := range list {
		out[v.key] = v.CourseTaskState
	}
	return out, nil
}

// SaveCourseTask stores the user's note and whether the task is done (the first
// done time is kept while it stays done).
func (s *SQLiteStore) SaveCourseTask(ctx context.Context, userID, courseID, key, note string, done bool) error {
	_, err := s.c().exec(ctx, `
		INSERT INTO user_course_tasks (user_id, course_id, task_key, note, done_at)
		VALUES ($1, $2, $3, $4, CASE WHEN $5 THEN NOW() END)
		ON CONFLICT (user_id, course_id, task_key) DO UPDATE SET note = excluded.note, updated_at = NOW(),
			done_at = CASE WHEN $5 THEN COALESCE(user_course_tasks.done_at, NOW()) END`, userID, courseID, key, note, done)
	if err != nil {
		return fmt.Errorf("save course task: %w", err)
	}
	return nil
}

// ChapterTask is the practical task JSON designed with a chapter ("{}" = none).
func (s *SQLiteStore) ChapterTask(ctx context.Context, userID, chapterID string) ([]byte, error) {
	var task string
	err := s.c().row(ctx, `SELECT task FROM chapters WHERE id = $1 AND user_id = $2`, chapterID, userID).Scan(&task)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("chapter task: %w", err)
	}
	return []byte(task), nil
}
