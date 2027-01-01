package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// SelectedCourse is the course the user chose last ("" = never chose one).
func (s *SQLiteStore) SelectedCourse(ctx context.Context, userID string) (string, error) {
	var id string
	err := s.c().row(ctx, `SELECT course_id FROM user_course_selections WHERE user_id = $1 ORDER BY id DESC LIMIT 1`, userID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("selected course: %w", err)
	}
	return id, nil
}

// SelectCourse makes courseID the current course. Choosing the current course
// again adds nothing (the rows are the history of switches).
func (s *SQLiteStore) SelectCourse(ctx context.Context, userID, courseID string) error {
	_, err := s.c().exec(ctx, `
		INSERT INTO user_course_selections (user_id, course_id)
		SELECT $1, $2 WHERE COALESCE(
			(SELECT course_id FROM user_course_selections WHERE user_id = $1 ORDER BY id DESC LIMIT 1), '') <> $2`, userID, courseID)
	if err != nil {
		return fmt.Errorf("select course: %w", err)
	}
	return nil
}

// LastReadLectures maps each concept to the lecture of it the user opened last
// (only lectures the user can still open).
func (s *SQLiteStore) LastReadLectures(ctx context.Context, userID string) (map[string]string, error) {
	type pair struct{ concept, lecture string }
	list, err := collect(s.c().query(ctx, `
		SELECT l.concept_id, l.id FROM user_lecture_progress p
		JOIN lectures l ON l.id = p.lecture_id AND `+openableLecture("l", "p.user_id")+`
		WHERE p.user_id = $1 ORDER BY p.last_seen_at`, userID), func(r rowScanner) (pair, error) {
		var p pair
		err := r.Scan(&p.concept, &p.lecture)
		return p, err
	})
	if err != nil {
		return nil, fmt.Errorf("last read lectures: %w", err)
	}
	out := make(map[string]string, len(list))
	for _, p := range list {
		out[p.concept] = p.lecture
	}
	return out, nil
}
