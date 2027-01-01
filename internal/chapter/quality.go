package chapter

import (
	"fmt"
	"strings"
)

// DocLink is an official document of a concept.
type DocLink struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

// Task is the practical task that closes a course the user made.
type Task struct {
	Title     string   `json:"title"`
	Situation string   `json:"situation"`
	Steps     []string `json:"steps"`
	// Done: how the learner knows the task is finished.
	Done []string `json:"done"`
}

const (
	maxCases     = 3
	maxDocLinks  = 3
	minTaskSteps = 3
	maxTaskSteps = 6
	maxTaskDone  = 3
	// minObjectives per new concept for a lecture with enough substance.
	minObjectives = 2
	// maxTaught objectives fit in one lecture (learning.MaxObjectivesPerLecture).
	maxTaught = 4
)

// handsOn marks objectives the learner does rather than explains.
var handsOn = []string{"측정", "재현", "구현", "진단", "비교", "고른", "고친", "줄인", "설계", "만든", "찾", "판단", "적용", "검증", "구한",
	"measure", "reproduce", "implement", "diagnose", "compare", "choose", "fix", "reduce", "design", "build", "find", "decide", "apply", "verify", "debug"}

// normalizeGrounding trims the practical parts of a draft to their limits.
func normalizeGrounding(d *Draft) {
	for i := range d.Concepts {
		x := &d.Concepts[i]
		x.PracticalCases = cleanLines(x.PracticalCases, maxCases)
		if len(x.DocLinks) > maxDocLinks {
			x.DocLinks = x.DocLinks[:maxDocLinks]
		}
	}
	t := &d.Task
	t.Title, t.Situation = clip(plainText(t.Title), maxTextRunes), clip(plainText(t.Situation), maxSummaryRunes)
	t.Steps, t.Done = cleanLines(t.Steps, maxTaskSteps), cleanLines(t.Done, maxTaskDone)
	if len(t.Steps) == 0 || len(t.Done) == 0 {
		t.Title = "" // a task nobody can carry out or finish is not shown
	}
}

func cleanLines(list []string, limit int) []string {
	out := []string{}
	for _, s := range list {
		if s = clip(plainText(s), maxTextRunes); s != "" && len(out) < limit {
			out = append(out, s)
		}
	}
	return out
}

// QualityProblems lists what keeps a valid draft from being useful to a
// university student or a working engineer. Checked when a course is designed,
// not when a stored draft is opened.
func QualityProblems(d Draft) []string {
	var problems []string
	objectives, doing := 0, 0
	for _, x := range d.Concepts {
		if x.Action == ActionReuse {
			continue
		}
		if len(x.Objectives) < minObjectives {
			problems = append(problems, fmt.Sprintf("%s: 학습 목표가 %d개뿐입니다 — %d개 이상 쓰세요", x.Name, len(x.Objectives), minObjectives))
		}
		if len(x.Objectives) > maxTaught {
			problems = append(problems, fmt.Sprintf("%s: 학습 목표가 %d개입니다 — 강의 한 편이 다루게 %d개 이하로 줄이거나 개념을 나누세요", x.Name, len(x.Objectives), maxTaught))
		}
		if len(x.PracticalCases) == 0 {
			problems = append(problems, fmt.Sprintf("%s: practical_cases 가 없습니다 — 현업에서 겪는 상황을 쓰세요", x.Name))
		}
		for _, o := range x.Objectives {
			objectives++
			if isHandsOn(o.Text) {
				doing++
			}
		}
	}
	if doing*3 < objectives {
		problems = append(problems, fmt.Sprintf("직접 해 보는 목표가 %d개 중 %d개뿐입니다 — 셋 중 하나 이상은 측정·재현·구현·진단·비교로 쓰세요", objectives, doing))
	}
	if strings.TrimSpace(d.Summary) == "" {
		problems = append(problems, "summary 가 없습니다 — 마치면 실무에서 할 수 있는 일을 쓰세요")
	}
	if d.Task.Title == "" || len(d.Task.Steps) < minTaskSteps {
		problems = append(problems, fmt.Sprintf("task 가 없거나 부족합니다 — 단계 %d개 이상과 끝났다고 볼 기준을 쓰세요", minTaskSteps))
	}
	return problems
}

func isHandsOn(text string) bool {
	text = strings.ToLower(text)
	for _, v := range handsOn {
		if strings.Contains(text, v) {
			return true
		}
	}
	return false
}
