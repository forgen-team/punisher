package learning

import "testing"

func TestObjectiveStage(t *testing.T) {
	cases := []struct {
		name string
		m    Mastery
		want string
	}{
		{"no evidence", Mastery{Best: BestNone}, StageNone},
		{"revealed once", Mastery{Best: BestRevealed}, StageSeen},
		{"followed with help", Mastery{Best: BestAided}, StageSeen},
		{"first unaided correct", Mastery{Best: BestUnaided, Box: 1}, StageFamiliar},
		{"failed after the first correct", Mastery{Best: BestUnaided, Box: 0}, StageSeen},
		{"second correct reaches the target", Mastery{Best: BestUnaided, Box: 2}, StageMastered},
		// 틀리면 내려간다 — 지금 박스로 정한다(최고 기록·이전 숙달은 붙잡지 않는다).
		{"failed while mastered drops to the current box", Mastery{Best: BestUnaided, Box: 0, Lapses: 1}, StageSeen},
		{"lapsed then answered alone again", Mastery{Best: BestUnaided, Box: 1, Lapses: 1}, StageFamiliar},
	}
	for _, c := range cases {
		if got := ObjectiveStage(c.m, DefaultMasteryTarget); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
	// A lower target (혼자 답함) makes the first unaided correct already mastered.
	if got := ObjectiveStage(Mastery{Best: BestUnaided, Box: 1}, LevelAlone); got != StageMastered {
		t.Errorf("target 3: got %q", got)
	}
	// …and a wrong answer after it drops it, though the best record stays unaided.
	if got := ObjectiveStage(Mastery{Best: BestUnaided, Box: 0}, LevelAlone); got != StageSeen {
		t.Errorf("target 3 after a wrong answer: got %q", got)
	}
}

func TestConceptStage(t *testing.T) {
	cases := []struct {
		name   string
		stages []string
		state  string
		want   string
	}{
		{"nothing", []string{StageNone, StageNone}, NotStarted, StageNone},
		{"lecture read, no check", []string{StageNone}, InProgress, StageSeen},
		{"completed lecture", nil, Completed, StageSeen},
		{"weakest objective decides", []string{StageMastered, StageFamiliar}, Completed, StageFamiliar},
		{"all mastered", []string{StageMastered, StageMastered}, Completed, StageMastered},
		{"one objective unchecked", []string{StageMastered, StageNone}, Completed, StageSeen},
		{"evidence without a lecture", []string{StageSeen}, NotStarted, StageSeen},
	}
	for _, c := range cases {
		if got := ConceptStage(c.stages, c.state); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestChapterProgress(t *testing.T) {
	order := []string{"a", "b", "c", "d"}
	stages := map[string]string{"a": StageMastered, "b": StageFamiliar, "c": StageSeen}
	states := map[string]string{"a": Completed, "b": Completed, "c": InProgress}
	p := ChapterProgress(order, stages, states)
	if p.Total != 4 || p.Mastered != 1 || p.Familiar != 1 || p.Seen != 1 || p.Next != "c" {
		t.Fatalf("progress = %+v", p)
	}
	// A lecture opened before any check counts as seen even without a stored stage.
	states["d"] = InProgress
	if p := ChapterProgress(order, stages, states); p.Seen != 2 {
		t.Fatalf("opened without a stage = %+v", p)
	}
	states["d"] = NotStarted
	// Every lecture read: no next lecture (what is left is review).
	states["c"], states["d"] = Completed, Known
	if p := ChapterProgress(order, stages, states); p.Next != "" || p.Mastered != 1 {
		t.Fatalf("all read = %+v", p)
	}
	all := map[string]string{"a": StageMastered, "b": StageMastered, "c": StageMastered, "d": StageMastered}
	if p := ChapterProgress(order, all, states); p.Mastered != 4 || p.Next != "" {
		t.Fatalf("all mastered = %+v", p)
	}
}
