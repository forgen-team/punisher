package learning

import "time"

// Digging ("파고들기"): from a lecture the learner opens another one, as many
// levels down as they like, and comes back to the spot they left. Pure; no I/O.

// DigEdge is one lecture opened from another.
type DigEdge struct {
	ID       int64
	ParentID string
	ChildID  string
	// Anchor: where in the parent the learner left off.
	Anchor string
	// Regenerated: the child is a new version of the parent, not a dig.
	Regenerated bool
	FirstAt     time.Time
	LastAt      time.Time
	// ClosedAt: when the learner went back to the parent (nil = still digging).
	ClosedAt *time.Time
}

// Trail is the open path that led to lectureID: the edges from the first
// lecture down to lectureID (empty = it was not opened by digging, or the
// learner already went back). The newest open edge wins when a lecture was
// opened from several places. New versions of a lecture are stepped through
// without a level of their own.
func Trail(edges []DigEdge, lectureID string) []DigEdge {
	newest := map[string]DigEdge{}
	for _, e := range edges {
		if e.ClosedAt != nil && !e.Regenerated {
			continue
		}
		if cur, ok := newest[e.ChildID]; !ok || !e.LastAt.Before(cur.LastAt) {
			newest[e.ChildID] = e
		}
	}
	var up []DigEdge
	seen := map[string]bool{lectureID: true}
	for at := lectureID; ; {
		e, ok := newest[at]
		if !ok || seen[e.ParentID] {
			break
		}
		if !e.Regenerated {
			up = append(up, e)
		}
		seen[e.ParentID] = true
		at = e.ParentID
	}
	for i, j := 0, len(up)-1; i < j; i, j = i+1, j-1 {
		up[i], up[j] = up[j], up[i]
	}
	return up
}

// TrailBackTo is the part of trail that closes when the learner returns to
// parentID, and the edge holding the spot to return to (ok=false: not on it).
func TrailBackTo(trail []DigEdge, parentID string) (closing []DigEdge, back DigEdge, ok bool) {
	for i, e := range trail {
		if e.ParentID == parentID {
			return trail[i:], e, true
		}
	}
	return nil, DigEdge{}, false
}
