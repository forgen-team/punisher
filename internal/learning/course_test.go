package learning

import (
	"reflect"
	"testing"
)

func TestCourseOrder(t *testing.T) {
	c := func(id string, depth int) TodayConcept { return TodayConcept{ID: id, Depth: depth} }
	concepts := []TodayConcept{c("deep", 3), c("b", 1), c("a", 1), c("mid", 2), c("added", 1), c("needs-later", 1)}
	edges := []PrereqEdge{{From: "b", To: "a"}, {From: "outside", To: "b"}, {From: "mid", To: "needs-later"}}
	got := CourseOrder(concepts, edges, map[string]int{"a": 0, "b": 1, "needs-later": 2, "mid": 3, "deep": 4})
	// Level by level; prerequisites first; an edge to a deeper level never pulls a lecture out of its level.
	if want := []string{"b", "a", "needs-later", "added", "mid", "deep"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("order = %v, want %v", got, want)
	}
}

func TestBuildTodayFollowsOneCourse(t *testing.T) {
	concepts := map[string]TodayConcept{}
	for _, x := range []struct{ id, area, state string }{{"os.a", "os", Completed}, {"os.b", "os", NotStarted}, {"os.c", "os", NotStarted}, {"db.a", "database", NotStarted}} {
		concepts[x.id] = TodayConcept{ID: x.id, Name: x.id, Area: x.area, Depth: 1, State: x.state, HasPending: x.state != Completed, PendingDepths: 1}
	}
	in := TodayInput{Concepts: concepts, Limit: 5, Edges: []PrereqEdge{{From: "db.a", To: "os.b"}},
		Goals:  []GoalInput{{ID: "g", Title: "g", Path: []string{"db.a"}}},
		Course: &CourseInput{Title: "운영체제", Order: []string{"os.a", "os.b", "os.c"}}}
	ids := []string{}
	for _, r := range BuildToday(in).Items {
		if r.Kind != RecCourse || r.Reason == "" {
			t.Fatalf("item = %+v", r)
		}
		ids = append(ids, r.ConceptID)
	}
	if want := []string{"os.b", "os.c"}; !reflect.DeepEqual(ids, want) {
		t.Fatalf("items = %v, want %v (only the course, in order, never locked)", ids, want)
	}
	if got := MissingBefore("os.b", map[string]bool{"os.a": true, "os.b": true}, concepts, in.Edges); !reflect.DeepEqual(got, []string{"db.a"}) {
		t.Fatalf("before = %v", got)
	}
}

func TestCourseAfter(t *testing.T) {
	concepts := map[string]TodayConcept{"t": {ID: "t", Area: "ai"}}
	edges := []PrereqEdge{}
	need := func(area string, n int) {
		for i := range n {
			id := area + string(rune('0'+i))
			concepts[id] = TodayConcept{ID: id, Area: area}
			edges = append(edges, PrereqEdge{From: id, To: "t"})
		}
	}
	need("sec", 3)
	if got := CourseAfter("ai", concepts, edges); got != "sec" {
		t.Fatalf("after = %q, want sec", got)
	}
	need("net", 2)
	need("arch", 2)
	need("dist", 3)
	if got := CourseAfter("ai", concepts, edges); got != "" {
		t.Fatalf("after = %q, want none (no area stands out)", got)
	}
}
