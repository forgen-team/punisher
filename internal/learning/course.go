package learning

import (
	"fmt"
	"sort"
)

// A course is one ordered list of lectures the learner takes from start to end:
// a curriculum area, or a chapter the learner made. One course is current at a time.

// A course is suggested first ("컴퓨터구조 코스를 먼저 들으면 좋아요") only when one
// other area stands out: at least minCourseLinks prerequisites come from it, and
// at least 1/maxCourseShare of everything needed from outside.
const (
	minCourseLinks = 3
	maxCourseShare = 3
)

// CourseOrder sorts an area's concepts for a course: level by level (depth),
// prerequisites first inside a level, then the curriculum's authored order.
func CourseOrder(concepts []TodayConcept, edges []PrereqEdge, authored map[string]int) []string {
	byID := make(map[string]TodayConcept, len(concepts))
	for _, c := range concepts {
		byID[c.ID] = c
	}
	waiting := map[string]int{}
	dependents := map[string][]string{}
	for _, e := range edges {
		from, okFrom := byID[e.From]
		to, okTo := byID[e.To]
		if okFrom && okTo && from.Depth <= to.Depth {
			waiting[e.To]++
			dependents[e.From] = append(dependents[e.From], e.To)
		}
	}
	rank := func(id string) int {
		if n, ok := authored[id]; ok {
			return n
		}
		return len(authored) // 지도에 나중에 더해진 개념은 그 단계의 끝으로
	}
	less := func(a, b string) bool {
		if byID[a].Depth != byID[b].Depth {
			return byID[a].Depth < byID[b].Depth
		}
		if rank(a) != rank(b) {
			return rank(a) < rank(b)
		}
		return a < b
	}
	ready := []string{}
	for id := range byID {
		if waiting[id] == 0 {
			ready = append(ready, id)
		}
	}
	out := make([]string, 0, len(byID))
	for len(ready) > 0 {
		sort.Slice(ready, func(i, j int) bool { return less(ready[i], ready[j]) })
		id := ready[0]
		ready = ready[1:]
		out = append(out, id)
		for _, d := range dependents[id] {
			if waiting[d]--; waiting[d] == 0 {
				ready = append(ready, d)
			}
		}
	}
	return out
}

// CourseAfter is the area whose course prepares best for area: the other area
// most of its prerequisites come from ("" = none stands out).
func CourseAfter(area string, concepts map[string]TodayConcept, edges []PrereqEdge) string {
	links, all := map[string]int{}, 0
	for _, e := range edges {
		from, okFrom := concepts[e.From]
		to, okTo := concepts[e.To]
		if okFrom && okTo && to.Area == area && from.Area != area && !to.Private && !from.Private {
			links[from.Area]++
			all++
		}
	}
	best := ""
	for a, n := range links {
		if n >= minCourseLinks && n*maxCourseShare >= all && (best == "" || n > links[best] || (n == links[best] && a < best)) {
			best = a
		}
	}
	return best
}

// MissingBefore lists target's direct prerequisites that are not in the course
// and not learned yet ("먼저 보면 좋아요") — a hint, never a lock.
func MissingBefore(target string, inCourse map[string]bool, concepts map[string]TodayConcept, edges []PrereqEdge) []string {
	out := []string{}
	for _, e := range edges {
		c, ok := concepts[e.From]
		if e.To == target && ok && !inCourse[e.From] && !c.Dismissed && !IsDone(NormalizeState(c.State)) {
			out = append(out, e.From)
		}
	}
	sort.Strings(out)
	return out
}

// CourseInput is the current course given to BuildToday (nil = none chosen).
type CourseInput struct {
	Title string
	Order []string
}

// addCourse recommends the course's next lectures in order. The order is the
// path, so a lecture whose prerequisite is elsewhere is still recommended.
func (b *todayBuilder) addCourse() {
	for _, id := range b.in.Course.Order {
		if b.full() {
			return
		}
		if c, ok := b.learnable(id); ok {
			b.add(c, Recommendation{Kind: RecCourse, Reason: fmt.Sprintf(inLocale(b.in.Locale,
				"지금 듣는 코스 '%s'의 다음 강의예요.", "The next lecture in your current course '%s'."), b.in.Course.Title)})
		}
	}
}
