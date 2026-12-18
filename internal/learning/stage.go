package learning

// Concept stages shown on the map and in chapter progress ('본 적 있음 · 익숙 · 숙달').
// They are computed from the existing review state (no table of their own):
//   - seen: the lecture was opened, or an answer was recorded (with help, revealed,
//     or alone but missed since — the current box fell to 0);
//   - familiar: the current box is ≥ 1 (the latest graded result was an unaided correct);
//   - mastered: the display level reached the learner's mastery target
//     (default LevelRemember = box 2, i.e. two unaided correct answers at least 12h apart)
//     and the current box has not dropped (box ≥ 1).
//
// A wrong answer resets the box to 0, so every stage follows the current state
// ('틀리면 내려가요') — not the best record or an earlier mastery.
const (
	StageNone     = ""
	StageSeen     = "seen"
	StageFamiliar = "familiar"
	StageMastered = "mastered"
)

var stageRank = map[string]int{StageNone: 0, StageSeen: 1, StageFamiliar: 2, StageMastered: 3}

// ObjectiveStage is the stage of one objective from its review state.
func ObjectiveStage(m Mastery, target int) string {
	switch {
	case m.Best == BestNone || m.Best == "":
		return StageNone
	case m.Box >= 1 && DisplayLevel(m) >= target:
		return StageMastered
	case m.Box >= 1:
		return StageFamiliar
	}
	return StageSeen
}

// ConceptStage is the weakest stage of the concept's active objectives; a
// concept whose lecture was opened (any state but not_started) is at least seen.
func ConceptStage(objectiveStages []string, conceptState string) string {
	stage := StageNone
	for i, s := range objectiveStages {
		if i == 0 || stageRank[s] < stageRank[stage] {
			stage = s
		}
	}
	if stage == StageNone && NormalizeState(conceptState) != NotStarted {
		return StageSeen
	}
	return stage
}

// ChapterProgressCount is one chapter's count per stage ('숙달 · 익숙 · 본 적 있음 / M')
// and the concept to continue with.
type ChapterProgressCount struct {
	Total    int
	Mastered int
	Familiar int
	Seen     int
	// Next: the first concept (chapter order) whose lecture is not done yet —
	// "" when every lecture is done (what is left is review, not a lecture).
	Next string
}

// ChapterProgress counts a chapter's concepts in their (prerequisite) order.
func ChapterProgress(order []string, stages, states map[string]string) ChapterProgressCount {
	p := ChapterProgressCount{Total: len(order)}
	for _, id := range order {
		switch ConceptStage([]string{stages[id]}, states[id]) {
		case StageMastered:
			p.Mastered++
		case StageFamiliar:
			p.Familiar++
		case StageSeen:
			p.Seen++
		}
		if p.Next == "" && !IsDone(states[id]) {
			p.Next = id
		}
	}
	return p
}
