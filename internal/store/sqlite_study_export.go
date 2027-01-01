package store

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/forgen-team/punisher/internal/curriculum"
	"github.com/forgen-team/punisher/internal/models"
)

// StudyExporter reads every study record of a user (GET /v1/export/study-records).
type StudyExporter interface {
	StudyRecords(ctx context.Context, userID string, loc *time.Location) ([]models.StudyRecord, error)
}

// touchedConceptsSQL: concepts the user did anything on. $1 = user.
const touchedConceptsSQL = `
	SELECT concept_id FROM user_concept_states WHERE user_id = $1 AND state <> 'not_started'
	UNION SELECT l.concept_id FROM user_lecture_progress p JOIN lectures l ON l.id = p.lecture_id WHERE p.user_id = $1
	UNION SELECT COALESCE(n.concept_id, l.concept_id) FROM notes n LEFT JOIN lectures l ON l.id = n.lecture_id
		WHERE n.user_id = $1 AND COALESCE(n.concept_id, l.concept_id) IS NOT NULL
	UNION SELECT j.value FROM inquiries i, json_each(i.concept_ids) j WHERE i.user_id = $1 AND i.answered_at IS NOT NULL
	UNION SELECT concept_id FROM user_misconceptions WHERE user_id = $1
	UNION SELECT concept_id FROM review_cards WHERE user_id = $1 AND deleted_at IS NULL AND concept_id IS NOT NULL
	UNION SELECT concept_id FROM user_objective_mastery WHERE user_id = $1`

// StudyRecords returns one record per touched concept (visible, not retired), by area then id.
// Days are computed in loc (nil = UTC).
func (s *SQLiteStore) StudyRecords(ctx context.Context, userID string, loc *time.Location) ([]models.StudyRecord, error) {
	if loc == nil {
		loc = time.UTC
	}
	var lang string
	if err := s.c().row(ctx, `SELECT `+userLocaleSQL("$1"), userID).Scan(&lang); err != nil {
		return nil, fmt.Errorf("study records locale: %w", err)
	}
	recs, activity, err := s.studyConcepts(ctx, userID)
	if err != nil {
		return nil, err
	}
	if len(recs) == 0 {
		return []models.StudyRecord{}, nil
	}
	byID := make(map[string]*models.StudyRecord, len(recs))
	ids := make([]string, 0, len(recs))
	for i := range recs {
		recs[i].AreaTitle = curriculum.AreaTitleIn(recs[i].Area, lang)
		byID[recs[i].ConceptID] = &recs[i]
		ids = append(ids, recs[i].ConceptID)
	}
	touch := func(id string, at time.Time) {
		if !at.IsZero() {
			activity[id] = append(activity[id], at)
		}
	}
	for _, fill := range []func(context.Context, string, map[string]*models.StudyRecord, func(string, time.Time)) error{
		s.studyLectures, s.studyNotes, s.studyInquiries, s.studyMisconceptions, s.studyCards,
	} {
		if err := fill(ctx, userID, byID, touch); err != nil {
			return nil, err
		}
	}
	mastery, err := s.ConceptsMastery(ctx, userID, ids)
	if err != nil {
		return nil, fmt.Errorf("study records mastery: %w", err)
	}
	for _, m := range mastery {
		if r := byID[m.ConceptID]; r != nil {
			r.Objectives = append(r.Objectives, m)
		}
	}
	for i := range recs {
		finishStudyRecord(&recs[i], activity[recs[i].ConceptID], loc)
	}
	return recs, nil
}

func (s *SQLiteStore) studyConcepts(ctx context.Context, userID string) ([]models.StudyRecord, map[string][]time.Time, error) {
	activity := map[string][]time.Time{}
	type row struct {
		rec     models.StudyRecord
		changed *time.Time
	}
	rows, err := collect(s.c().query(ctx, `
		SELECT c.id, `+locName("c", userLocaleSQL("$1"))+`, c.area, `+locSummary("c", userLocaleSQL("$1"))+`, c.depth,
			COALESCE(st.state, ''), st.updated_at
		FROM concepts c
		LEFT JOIN user_concept_states st ON st.concept_id = c.id AND st.user_id = $1
		WHERE c.id IN (`+touchedConceptsSQL+`) AND c.status <> 'retired' AND `+visibleTo("c", "$1")+`
		ORDER BY c.area, c.id`, userID),
		func(r rowScanner) (row, error) {
			var x row
			err := r.Scan(&x.rec.ConceptID, &x.rec.Name, &x.rec.Area, &x.rec.Summary, &x.rec.Depth, &x.rec.State, nts(&x.changed))
			return x, err
		})
	if err != nil {
		return nil, nil, fmt.Errorf("study records concepts: %w", err)
	}
	out := make([]models.StudyRecord, 0, len(rows))
	for _, x := range rows {
		if x.changed != nil && x.rec.State != "" && x.rec.State != "not_started" {
			activity[x.rec.ConceptID] = append(activity[x.rec.ConceptID], *x.changed)
		}
		out = append(out, x.rec)
	}
	return out, activity, nil
}

func (s *SQLiteStore) studyLectures(ctx context.Context, userID string, by map[string]*models.StudyRecord, touch func(string, time.Time)) error {
	type row struct {
		concept string
		l       models.StudyRecordLecture
	}
	rows, err := collect(s.c().query(ctx, `
		SELECT l.concept_id, l.id, l.title, p.percent, p.started_at, p.last_seen_at, p.completed_at
		FROM user_lecture_progress p JOIN lectures l ON l.id = p.lecture_id AND `+openableLecture("l", "p.user_id")+`
		WHERE p.user_id = $1 ORDER BY p.started_at, l.id`, userID),
		func(r rowScanner) (row, error) {
			var x row
			err := r.Scan(&x.concept, &x.l.ID, &x.l.Title, &x.l.Percent, ts(&x.l.StartedAt), ts(&x.l.LastSeenAt), nts(&x.l.CompletedAt))
			return x, err
		})
	if err != nil {
		return fmt.Errorf("study records lectures: %w", err)
	}
	for _, x := range rows {
		if r := by[x.concept]; r != nil {
			r.Lectures = append(r.Lectures, x.l)
			touch(x.concept, x.l.StartedAt)
			if x.l.CompletedAt != nil {
				touch(x.concept, *x.l.CompletedAt)
			}
		}
	}
	return nil
}

func (s *SQLiteStore) studyNotes(ctx context.Context, userID string, by map[string]*models.StudyRecord, touch func(string, time.Time)) error {
	type row struct {
		concept string
		n       models.StudyRecordNote
	}
	rows, err := collect(s.c().query(ctx, `
		SELECT COALESCE(n.concept_id, l.concept_id), n.kind, n.quote, n.body, COALESCE(n.lecture_id, ''), n.created_at
		FROM notes n LEFT JOIN lectures l ON l.id = n.lecture_id
		WHERE n.user_id = $1 AND COALESCE(n.concept_id, l.concept_id) IS NOT NULL ORDER BY n.created_at, n.id`, userID),
		func(r rowScanner) (row, error) {
			var x row
			err := r.Scan(&x.concept, &x.n.Kind, &x.n.Quote, &x.n.Body, &x.n.LectureID, ts(&x.n.CreatedAt))
			return x, err
		})
	if err != nil {
		return fmt.Errorf("study records notes: %w", err)
	}
	for _, x := range rows {
		if r := by[x.concept]; r != nil {
			r.Notes = append(r.Notes, x.n)
			touch(x.concept, x.n.CreatedAt)
		}
	}
	return nil
}

func (s *SQLiteStore) studyInquiries(ctx context.Context, userID string, by map[string]*models.StudyRecord, touch func(string, time.Time)) error {
	type row struct {
		concept string
		q       models.StudyRecordInquiry
	}
	rows, err := collect(s.c().query(ctx, `
		SELECT j.value, i.id, i.question, COALESCE(json_extract(i.content, '$.title'), ''), i.answered_at
		FROM inquiries i, json_each(i.concept_ids) j
		WHERE i.user_id = $1 AND i.answered_at IS NOT NULL ORDER BY i.answered_at, i.id`, userID),
		func(r rowScanner) (row, error) {
			var x row
			err := r.Scan(&x.concept, &x.q.ID, &x.q.Question, &x.q.Title, ts(&x.q.AnsweredAt))
			return x, err
		})
	if err != nil {
		return fmt.Errorf("study records inquiries: %w", err)
	}
	for _, x := range rows {
		if r := by[x.concept]; r != nil {
			r.Inquiries = append(r.Inquiries, x.q)
			touch(x.concept, x.q.AnsweredAt)
		}
	}
	return nil
}

func (s *SQLiteStore) studyMisconceptions(ctx context.Context, userID string, by map[string]*models.StudyRecord, touch func(string, time.Time)) error {
	type row struct {
		concept string
		m       models.StudyRecordMisconception
	}
	rows, err := collect(s.c().query(ctx, `
		SELECT concept_id, text, status, created_at, resolved_at FROM user_misconceptions
		WHERE user_id = $1 ORDER BY created_at, id`, userID),
		func(r rowScanner) (row, error) {
			var x row
			err := r.Scan(&x.concept, &x.m.Text, &x.m.Status, ts(&x.m.CreatedAt), nts(&x.m.ResolvedAt))
			return x, err
		})
	if err != nil {
		return fmt.Errorf("study records misconceptions: %w", err)
	}
	for _, x := range rows {
		if r := by[x.concept]; r != nil {
			r.Misconceptions = append(r.Misconceptions, x.m)
			touch(x.concept, x.m.CreatedAt)
		}
	}
	return nil
}

func (s *SQLiteStore) studyCards(ctx context.Context, userID string, by map[string]*models.StudyRecord, touch func(string, time.Time)) error {
	type row struct {
		concept string
		c       models.StudyRecordCard
	}
	rows, err := collect(s.c().query(ctx, `
		SELECT concept_id, question, answer, reps, next_review_at, COALESCE(source_url, ''), created_at FROM review_cards
		WHERE user_id = $1 AND deleted_at IS NULL AND concept_id IS NOT NULL ORDER BY created_at, id`, userID),
		func(r rowScanner) (row, error) {
			var x row
			err := r.Scan(&x.concept, &x.c.Question, &x.c.Answer, &x.c.Reps, nts(&x.c.NextReviewAt), &x.c.SourceURL, ts(&x.c.CreatedAt))
			return x, err
		})
	if err != nil {
		return fmt.Errorf("study records cards: %w", err)
	}
	for _, x := range rows {
		if r := by[x.concept]; r != nil {
			r.Cards = append(r.Cards, x.c)
			touch(x.concept, x.c.CreatedAt)
		}
	}
	return nil
}

// finishStudyRecord fills first/last activity and the distinct local days, and never leaves a nil slice.
func finishStudyRecord(r *models.StudyRecord, activity []time.Time, loc *time.Location) {
	sort.Slice(activity, func(i, j int) bool { return activity[i].Before(activity[j]) })
	r.Days = []string{}
	for _, at := range activity {
		if day := at.In(loc).Format("2006-01-02"); len(r.Days) == 0 || r.Days[len(r.Days)-1] != day {
			r.Days = append(r.Days, day)
		}
	}
	if len(activity) > 0 {
		first, last := activity[0], activity[len(activity)-1]
		r.FirstAt, r.LastAt = &first, &last
	}
	if r.Objectives == nil {
		r.Objectives = []models.ObjectiveMastery{}
	}
	if r.Lectures == nil {
		r.Lectures = []models.StudyRecordLecture{}
	}
	if r.Notes == nil {
		r.Notes = []models.StudyRecordNote{}
	}
	if r.Inquiries == nil {
		r.Inquiries = []models.StudyRecordInquiry{}
	}
	if r.Misconceptions == nil {
		r.Misconceptions = []models.StudyRecordMisconception{}
	}
	if r.Cards == nil {
		r.Cards = []models.StudyRecordCard{}
	}
}
