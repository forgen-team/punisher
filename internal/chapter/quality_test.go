package chapter

import "testing"

func TestQualityProblems(t *testing.T) {
	obj := []Objective{{Text: "파티션을 설명한다", Depth: 1}, {Text: "컨슈머 지연을 재현하고 진단한다", Depth: 2}}
	good := Draft{Summary: "컨슈머 지연의 원인을 좁힐 수 있어요",
		Concepts: []Concept{{Name: "파티션", Action: ActionCreate, Objectives: obj, PracticalCases: []string{"지연이 10분까지 쌓인 컨슈머"}}, {Name: "큐", Action: ActionReuse}},
		Task:     Task{Title: "지연 진단", Steps: []string{"a", "b", "c"}, Done: []string{"d"}}}
	if p := QualityProblems(good); len(p) != 0 {
		t.Fatalf("good draft: %v", p)
	}
	bad := Draft{Concepts: []Concept{{Name: "파티션", Action: ActionCreate, Objectives: obj[:1]}}}
	if p := QualityProblems(bad); len(p) != 5 { // objectives, case, hands-on, summary, task
		t.Fatalf("bad draft: %v", p)
	}
}

func TestObjectivesShareTheConceptDepth(t *testing.T) {
	x := Concept{Name: "리밸런스", Area: "distributed", Depth: 2, Objectives: []Objective{{Text: "구분한다", Depth: 2}, {Text: "재현한다", Depth: 3}, {Text: "설명한다", Depth: 1}}}
	validateNew("concepts[0]", &x, map[string]bool{"distributed": true}, func(f string, a ...any) { t.Errorf(f, a...) })
	for _, o := range x.Objectives {
		if o.Depth != 2 {
			t.Errorf("%s would be left out of the lecture (depth %d)", o.Text, o.Depth)
		}
	}
}
