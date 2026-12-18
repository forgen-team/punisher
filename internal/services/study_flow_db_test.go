package services

import (
	"context"
	"strings"
	"testing"

	"github.com/forgen-team/punisher/internal/chapter"
	"github.com/forgen-team/punisher/internal/learning"
)

// openTestChapter designs and opens a chapter: the seed concept (reused) and
// five new concepts a → e in prerequisite order. Returns the chapter id.
func openTestChapter(t *testing.T, s *Service, user, seed string) string {
	t.Helper()
	ctx := context.Background()
	concept := func(key, prereq string) string {
		return `{"key":"` + key + `","name":"` + key + ` 개념","area":"os","depth":1,"summary":"s","objectives":[{"text":"설명한다","depth":1}],"prerequisites":["` + prereq + `"]}`
	}
	draft := `{"title":"운영체제 더 깊게","summary":"요약","concepts":[` + strings.Join([]string{
		`{"existing_id":"` + seed + `"}`, concept("a", seed), concept("b", "a"), concept("c", "b"), concept("d", "c"), concept("e", "d")}, ",") + `]}`
	s.LLM = &sequenceLLM{texts: []string{draft}}
	res, err := s.CreateChapterDraft(ctx, user, ChapterRequest{FreeText: "운영체제 더 깊게"})
	if err != nil {
		t.Fatalf("draft: %v", err)
	}
	id, err := s.ApplyChapterDraft(ctx, user, res.DraftID)
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	return id
}

// TestChapterProgressAndStages: '숙달 N/M' counts every chapter concept (reused
// ones too) from the computed stage, and the next concept is the first one not read.
func TestChapterProgressAndStages(t *testing.T) {
	s, user := dbService(t)
	ctx := context.Background()
	seed := firstConceptWithObjectives(t, s)
	chapterID := openTestChapter(t, s, user, seed)
	a := chapter.OwnerPrefix(user) + ".a"

	list, err := s.ChapterProgress(ctx, user)
	if err != nil || len(list) != 1 {
		t.Fatalf("progress = %+v (%v)", list, err)
	}
	p := list[0]
	if p.ID != chapterID || p.Title != "운영체제 더 깊게" || p.Total != 6 || p.Mastered != 0 || p.Familiar != 0 || p.Seen != 0 || p.Next == nil || p.Next.ConceptID != seed {
		t.Fatalf("fresh chapter = %+v next=%+v", p, p.Next)
	}

	// The seed concept: lecture read and every objective answered alone twice (box 2) → mastered.
	if _, err := s.Store.SetConceptState(ctx, user, seed, learning.Completed); err != nil {
		t.Fatal(err)
	}
	if _, err := testDB(s).ExecContext(ctx, `INSERT INTO user_objective_mastery (user_id, objective_id, concept_id, box, best)
		SELECT ?, id, concept_id, 2, 'unaided' FROM objectives WHERE concept_id = ? AND status = 'active'`, user, seed); err != nil {
		t.Fatal(err)
	}
	// a: lecture opened, no check yet → seen.
	if _, err := s.Store.SetConceptState(ctx, user, a, learning.InProgress); err != nil {
		t.Fatal(err)
	}

	list, err = s.ChapterProgress(ctx, user)
	if err != nil || len(list) != 1 {
		t.Fatalf("progress = %+v (%v)", list, err)
	}
	if p := list[0]; p.Mastered != 1 || p.Familiar != 0 || p.Seen != 1 || p.Next == nil || p.Next.ConceptID != a || p.Next.Name != "a 개념" {
		t.Fatalf("after mastering the seed = %+v next=%+v", p, p.Next)
	}

	stages, err := s.MasteryBatch(ctx, user, []string{seed, a, chapter.OwnerPrefix(user) + ".b"})
	if err != nil || len(stages) != 3 {
		t.Fatalf("batch = %+v (%v)", stages, err)
	}
	want := []string{learning.StageMastered, learning.StageSeen, learning.StageNone}
	for i, st := range stages {
		if st.Stage != want[i] {
			t.Errorf("%s stage = %q, want %q", st.ConceptID, st.Stage, want[i])
		}
	}

	// A failed answer while mastered drops the seed to its current box (seen): 틀리면 내려가요.
	if _, err := testDB(s).ExecContext(ctx, `UPDATE user_objective_mastery SET box = 0, lapses = 1 WHERE user_id = ? AND concept_id = ?`, user, seed); err != nil {
		t.Fatal(err)
	}
	one, err := s.Mastery(ctx, user, seed)
	if err != nil || one.Stage != learning.StageSeen {
		t.Fatalf("after a lapse = %+v (%v)", one.ConceptMasterySummary, err)
	}
	list, err = s.ChapterProgress(ctx, user)
	if err != nil || len(list) != 1 || list[0].Mastered != 0 || list[0].Seen != 2 {
		t.Fatalf("progress after a lapse = %+v (%v)", list, err)
	}

	// '필요 없음' concepts leave the chapter: not counted, never the next concept.
	if err := s.Store.DismissConcept(ctx, user, a); err != nil {
		t.Fatal(err)
	}
	list, err = s.ChapterProgress(ctx, user)
	if err != nil || len(list) != 1 {
		t.Fatalf("progress = %+v (%v)", list, err)
	}
	if p := list[0]; p.Total != 5 || p.Seen != 1 || p.Next == nil || p.Next.ConceptID == a {
		t.Fatalf("after dismissing a = %+v next=%+v", p, p.Next)
	}
}
