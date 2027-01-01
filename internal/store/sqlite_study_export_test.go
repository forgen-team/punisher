package store

import (
	"context"
	"testing"
	"time"
)

// TestStudyRecords: only touched concepts come back, with their notes and
// misconceptions, and the activity days are counted in the requested zone.
func TestStudyRecords(t *testing.T) {
	s, _ := newTestStore(t)
	ctx := context.Background()
	empty, err := s.StudyRecords(ctx, testUser, nil)
	if err != nil || len(empty) != 0 {
		t.Fatalf("fresh user: %v %v", empty, err)
	}
	concept, _ := prereqPair(t, s)
	if _, err := s.SetConceptState(ctx, testUser, concept, "in_progress"); err != nil {
		t.Fatal(err)
	}
	// 15:30 UTC = 다음 날 00:30 KST
	if _, err := s.c().exec(ctx, `INSERT INTO notes (id, user_id, concept_id, kind, quote, body, created_at, updated_at)
		VALUES ('n1', $1, $2, 'highlight', '인용', '내 메모', '2026-12-01T15:30:00.000Z', '2026-12-01T15:30:00.000Z')`, testUser, concept); err != nil {
		t.Fatal(err)
	}
	if _, err := s.c().exec(ctx, `INSERT INTO user_misconceptions (id, user_id, concept_id, text, status, created_at)
		VALUES ('m1', $1, $2, '헷갈림', 'open', '2026-12-01T01:00:00.000Z')`, testUser, concept); err != nil {
		t.Fatal(err)
	}
	if _, err := s.c().exec(ctx, `INSERT INTO notes (id, user_id, kind, body) VALUES ('n2', $1, 'note', '개념 없는 메모')`, testUser); err != nil {
		t.Fatal(err)
	}
	kst, _ := time.LoadLocation("Asia/Seoul")
	recs, err := s.StudyRecords(ctx, testUser, kst)
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 1 || recs[0].ConceptID != concept || recs[0].Name == "" || recs[0].AreaTitle == "" || recs[0].State != "in_progress" {
		t.Fatalf("records %+v", recs)
	}
	r := recs[0]
	if len(r.Notes) != 1 || r.Notes[0].Body != "내 메모" || len(r.Misconceptions) != 1 || r.Lectures == nil || r.Cards == nil {
		t.Fatalf("sections %+v", r)
	}
	if len(r.Days) < 2 || r.Days[0] != "2026-12-01" || r.Days[1] != "2026-12-02" || r.FirstAt == nil {
		t.Fatalf("days %v", r.Days)
	}
}
