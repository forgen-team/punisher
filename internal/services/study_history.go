package services

import (
	"context"
	"sort"
	"time"

	"github.com/forgen-team/punisher/internal/learning"
	"github.com/forgen-team/punisher/internal/store"
)

// HistoryNode is a concept the user studied, with what they dug into from it.
type HistoryNode struct {
	ConceptID   string     `json:"conceptId"`
	Name        string     `json:"name"`
	LectureID   string     `json:"lectureId"`
	Course      string     `json:"course,omitempty"`
	Number      int        `json:"number,omitempty"`
	Percent     int        `json:"percent"`
	LastAt      *time.Time `json:"lastAt,omitempty"`
	CompletedAt *time.Time `json:"completedAt,omitempty"`
	Questions   int        `json:"questions"`
	Notes       int        `json:"notes"`
	// Missed: check items not answered correctly unaided.
	Missed   int           `json:"missed"`
	Children []HistoryNode `json:"children"`
}

// CourseHistory is one course as the user actually studied it.
type CourseHistory struct {
	// ID is "" for lectures that belong to no course.
	ID        string        `json:"id"`
	Title     string        `json:"title"`
	Current   bool          `json:"current"`
	Done      int           `json:"done"`
	Total     int           `json:"total"`
	StartedAt *time.Time    `json:"startedAt,omitempty"`
	LastAt    *time.Time    `json:"lastAt,omitempty"`
	Dug       int           `json:"dug"`
	Questions int           `json:"questions"`
	OnlyDug   bool          `json:"onlyDug"`
	Lectures  []HistoryNode `json:"lectures"`
}

// RecordEvent is one line of "이렇게 공부했어요".
type RecordEvent struct {
	// Kind: started | dug | returned | question | note | check | completed.
	Kind      string    `json:"kind"`
	At        time.Time `json:"at"`
	LectureID string    `json:"lectureId,omitempty"`
	Anchor    string    `json:"anchor,omitempty"`
	// Text: the question or note, or the name of the lecture dug into.
	Text string `json:"text,omitempty"`
	// Level: how deep a dig was (1 = from this lecture).
	Level   int `json:"level,omitempty"`
	Correct int `json:"correct,omitempty"`
	Total   int `json:"total,omitempty"`
}

// ConceptRecord is how the user studied one lecture.
type ConceptRecord struct {
	HistoryNode
	CourseID string        `json:"courseId,omitempty"`
	Events   []RecordEvent `json:"events"`
}

// conceptStudy is a concept's reading over all versions of its lecture.
type conceptStudy struct {
	node      HistoryNode
	startedAt *time.Time
	digs      []learning.DigEdge
	children  []string
}

// historyBook joins the courses with what was read and dug into.
type historyBook struct {
	book    *courseBook
	log     *studyLog
	studies map[string]*conceptStudy
	dug     map[string]bool // concepts opened from another lecture
	places  map[string]coursePlace
}

func (s *Service) loadHistory(ctx context.Context, userID, conceptID string) (*historyBook, []store.StudyEvent, error) {
	book, err := s.loadCourses(ctx, userID)
	if err != nil {
		return nil, nil, err
	}
	log, err := s.loadStudyLog(ctx, userID)
	if err != nil {
		return nil, nil, err
	}
	events, err := s.Store.StudyEvents(ctx, userID, conceptID)
	if err != nil {
		return nil, nil, err
	}
	h := &historyBook{book: book, log: log, studies: map[string]*conceptStudy{}, dug: map[string]bool{}, places: book.places()}
	for _, l := range log.lectures {
		h.addLecture(l)
	}
	for _, e := range log.edges {
		h.addDig(e)
	}
	for _, e := range events {
		h.addEvent(e)
	}
	return h, events, nil
}

func later(a, b *time.Time) bool { return a != nil && (b == nil || a.After(*b)) }

func (h *historyBook) addLecture(l store.StudiedLecture) {
	c := h.studies[l.ConceptID]
	if c == nil {
		p := h.places[l.ConceptID]
		c = &conceptStudy{node: HistoryNode{ConceptID: l.ConceptID, Name: l.ConceptName, Course: p.title, Number: p.number, Children: []HistoryNode{}}}
		h.studies[l.ConceptID] = c
	}
	if c.node.LectureID == "" || later(l.LastSeenAt, c.node.LastAt) {
		c.node.LectureID, c.node.Percent = l.ID, l.Percent
	}
	if later(l.LastSeenAt, c.node.LastAt) {
		c.node.LastAt = l.LastSeenAt
	}
	if later(l.CompletedAt, c.node.CompletedAt) {
		c.node.CompletedAt = l.CompletedAt
	}
	if l.StartedAt != nil && (c.startedAt == nil || l.StartedAt.Before(*c.startedAt)) {
		c.startedAt = l.StartedAt
	}
}

func (h *historyBook) addDig(e learning.DigEdge) {
	from, to := h.log.byID[e.ParentID].ConceptID, h.log.byID[e.ChildID].ConceptID
	parent, child := h.studies[from], h.studies[to]
	if e.Regenerated || parent == nil || child == nil || from == to {
		return
	}
	parent.digs = append(parent.digs, e)
	h.dug[to] = true
	for _, id := range parent.children {
		if id == to {
			return
		}
	}
	parent.children = append(parent.children, to)
	if later(&e.LastAt, child.node.LastAt) {
		child.node.LastAt = &e.LastAt
	}
}

func (h *historyBook) addEvent(e store.StudyEvent) {
	c := h.studies[e.ConceptID]
	if c == nil {
		return
	}
	switch e.Kind {
	case store.EventQuestion:
		c.node.Questions++
	case store.EventNote:
		c.node.Notes++
	case store.EventCheck:
		c.node.Missed += max(0, e.Total-e.Correct)
	}
}

// tree is the concept with everything dug into from it, at any depth. Each
// concept appears once per tree, so digging in circles ends.
func (h *historyBook) tree(id string, seen map[string]bool) HistoryNode {
	seen[id] = true
	c := h.studies[id]
	n := c.node
	n.Children = []HistoryNode{}
	for _, child := range c.children {
		if !seen[child] {
			n.Children = append(n.Children, h.tree(child, seen))
		}
	}
	return n
}

func countNodes(nodes []HistoryNode) (lectures, questions int) {
	for _, n := range nodes {
		l, q := countNodes(n.Children)
		lectures, questions = lectures+1+l, questions+n.Questions+q
	}
	return lectures, questions
}

func (h *historyBook) course(d CourseSummary, ids []string) CourseHistory {
	out := CourseHistory{ID: d.ID, Title: d.Title, Current: d.Current, Done: d.Done, Total: d.Total, OnlyDug: true, Lectures: []HistoryNode{}}
	for _, id := range ids {
		c := h.studies[id]
		if c == nil {
			continue
		}
		n := h.tree(id, map[string]bool{})
		out.Lectures = append(out.Lectures, n)
		dug, asked := countNodes(n.Children)
		out.Dug, out.Questions = out.Dug+dug, out.Questions+asked+n.Questions
		out.OnlyDug = out.OnlyDug && h.dug[id]
		if later(c.node.LastAt, out.LastAt) {
			out.LastAt = c.node.LastAt
		}
		if c.startedAt != nil && (out.StartedAt == nil || c.startedAt.Before(*out.StartedAt)) {
			out.StartedAt = c.startedAt
		}
	}
	return out
}

// HistoryByCourse lists the courses the user studied: the current one first,
// then the most recent.
func (s *Service) HistoryByCourse(ctx context.Context, userID string) ([]CourseHistory, error) {
	h, _, err := s.loadHistory(ctx, userID, "")
	if err != nil {
		return nil, err
	}
	out := []CourseHistory{}
	placed := map[string]bool{}
	for _, d := range h.book.defs {
		for _, id := range d.order {
			placed[id] = true
		}
		if c := h.course(h.book.detail(d).CourseSummary, d.order); len(c.Lectures) > 0 {
			out = append(out, c)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Current != out[j].Current {
			return out[i].Current
		}
		return later(out[i].LastAt, out[j].LastAt)
	})
	rest := []string{}
	for _, l := range h.log.lectures {
		if !placed[l.ConceptID] {
			placed[l.ConceptID] = true
			rest = append(rest, l.ConceptID)
		}
	}
	if c := h.course(CourseSummary{Total: len(rest)}, rest); len(c.Lectures) > 0 {
		out = append(out, c)
	}
	return out, nil
}

// ConceptRecord is the record of one lecture (store.ErrNotFound when never read).
func (s *Service) ConceptRecord(ctx context.Context, userID, conceptID string) (ConceptRecord, error) {
	h, events, err := s.loadHistory(ctx, userID, conceptID)
	if err != nil {
		return ConceptRecord{}, err
	}
	c := h.studies[conceptID]
	if c == nil {
		return ConceptRecord{}, store.ErrNotFound
	}
	out := ConceptRecord{HistoryNode: h.tree(conceptID, map[string]bool{}), CourseID: h.places[conceptID].id, Events: []RecordEvent{}}
	if c.startedAt != nil {
		out.Events = append(out.Events, RecordEvent{Kind: "started", At: *c.startedAt})
	}
	out.Events = append(out.Events, h.digEvents(conceptID, 1, map[string]bool{conceptID: true})...)
	for _, e := range events {
		out.Events = append(out.Events, RecordEvent{Kind: e.Kind, At: e.At, LectureID: e.LectureID, Anchor: e.Anchor, Text: e.Text, Correct: e.Correct, Total: e.Total})
	}
	if c.node.CompletedAt != nil {
		out.Events = append(out.Events, RecordEvent{Kind: "completed", At: *c.node.CompletedAt})
	}
	sort.SliceStable(out.Events, func(i, j int) bool { return out.Events[i].At.Before(out.Events[j].At) })
	return out, nil
}

// digEvents are the digs below a concept, and the returns to it (level 1 only).
func (h *historyBook) digEvents(id string, level int, seen map[string]bool) []RecordEvent {
	out := []RecordEvent{}
	for _, e := range h.studies[id].digs {
		to := h.log.byID[e.ChildID]
		out = append(out, RecordEvent{Kind: "dug", At: e.FirstAt, LectureID: e.ChildID, Anchor: "", Text: to.ConceptName, Level: level})
		if level == 1 && e.ClosedAt != nil {
			out = append(out, RecordEvent{Kind: "returned", At: *e.ClosedAt, LectureID: e.ParentID, Anchor: e.Anchor})
		}
		if !seen[to.ConceptID] {
			seen[to.ConceptID] = true
			out = append(out, h.digEvents(to.ConceptID, level+1, seen)...)
		}
	}
	return out
}
