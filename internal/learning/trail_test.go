package learning

import (
	"strings"
	"testing"
	"time"
)

func dig(id int64, parent, child string, minute int) DigEdge {
	at := time.Date(2027, 1, 1, 10, minute, 0, 0, time.UTC)
	return DigEdge{ID: id, ParentID: parent, ChildID: child, Anchor: "at-" + child, FirstAt: at, LastAt: at}
}

func path(trail []DigEdge) string {
	out := []string{}
	for _, e := range trail {
		out = append(out, e.ParentID)
	}
	return strings.Join(out, ">")
}

func TestTrailHasNoDepthLimit(t *testing.T) {
	edges := []DigEdge{}
	names := strings.Split("abcdefghijklmnopqrstuvwxyz", "")
	for i := 1; i < len(names); i++ {
		edges = append(edges, dig(int64(i), names[i-1], names[i], i))
	}
	if got := Trail(edges, "z"); len(got) != 25 || got[0].ParentID != "a" || got[24].ParentID != "y" {
		t.Fatalf("trail = %s", path(got))
	}
}

func TestTrailNewestClosedRegeneratedAndCycle(t *testing.T) {
	closed := time.Now()
	edges := []DigEdge{dig(1, "a", "b", 1), dig(2, "x", "b", 2), dig(3, "b", "c", 3)}
	if got := path(Trail(edges, "c")); got != "x>b" {
		t.Errorf("newest parent: %s", got)
	}
	edges[1].ClosedAt = &closed
	if got := path(Trail(edges, "c")); got != "a>b" {
		t.Errorf("closed edge is skipped: %s", got)
	}
	version := dig(4, "c", "c2", 4)
	version.Regenerated = true
	if got := path(Trail(append(edges, version), "c2")); got != "a>b" {
		t.Errorf("a new version keeps the trail: %s", got)
	}
	if got := path(Trail(append(edges, dig(5, "c", "a", 5)), "c")); got != "a>b" {
		t.Errorf("a cycle ends: %s", got)
	}
	if got := Trail(edges, "a"); len(got) != 0 {
		t.Errorf("the first lecture has no trail: %s", path(got))
	}
}

func TestTrailBackTo(t *testing.T) {
	trail := Trail([]DigEdge{dig(1, "a", "b", 1), dig(2, "b", "c", 2), dig(3, "c", "d", 3)}, "d")
	closing, back, ok := TrailBackTo(trail, "b")
	if !ok || len(closing) != 2 || back.Anchor != "at-c" {
		t.Fatalf("one step: %d %+v %v", len(closing), back, ok)
	}
	if closing, back, ok = TrailBackTo(trail, "a"); !ok || len(closing) != 3 || back.Anchor != "at-b" {
		t.Fatalf("to the start: %d %+v %v", len(closing), back, ok)
	}
	if _, _, ok = TrailBackTo(trail, "zz"); ok {
		t.Fatal("a lecture off the trail")
	}
}
