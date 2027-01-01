package services

import (
	"context"
	"fmt"
	"strings"
	"sync"

	seed "github.com/forgen-team/punisher/curriculum"
	"github.com/forgen-team/punisher/internal/curriculum"
	"github.com/forgen-team/punisher/internal/learning"
	"github.com/forgen-team/punisher/internal/store"
)

// Course kinds and id prefixes ("area-os", "chapter-<uuid>").
const (
	CourseArea    = "area"
	CourseChapter = "chapter"
)

// Lecture states in a course.
const (
	courseDone = "done"
	courseNow  = "now"
	courseTodo = "todo"
)

// CourseLecture is one numbered lecture of a course.
type CourseLecture struct {
	Number    int    `json:"number"`
	ConceptID string `json:"conceptId"`
	Name      string `json:"name"`
	Depth     int    `json:"depth"`
	State     string `json:"state"`
	// LectureID: the lecture to open. "" = nothing in progress → the start screen
	// opens or makes the lecture of what is left (never one already finished).
	LectureID   string `json:"lectureId,omitempty"`
	Anchor      string `json:"anchor,omitempty"`
	Percent     int    `json:"percent,omitempty"`
	MinutesLeft int    `json:"minutesLeft"`
	// Before: unlearned prerequisites taught in another course ("먼저 보면 좋아요").
	Before []CourseBefore `json:"before"`
}

// CourseBefore is a prerequisite outside the course.
type CourseBefore struct {
	ConceptID string `json:"conceptId"`
	Name      string `json:"name"`
	Course    string `json:"course"`
}

// CourseSummary is one course on the picker and on Today.
type CourseSummary struct {
	ID               string         `json:"id"`
	Kind             string         `json:"kind"`
	Title            string         `json:"title"`
	Outcome          string         `json:"outcome"`
	Total            int            `json:"total"`
	Done             int            `json:"done"`
	RemainingMinutes int            `json:"remainingMinutes"`
	Current          bool           `json:"current"`
	Next             *CourseLecture `json:"next"`
	// After: the unfinished course that prepares best for this one ("" = none).
	After string `json:"after,omitempty"`
}

// CourseDetail is a course with every lecture in order.
type CourseDetail struct {
	CourseSummary
	Lectures []CourseLecture `json:"lectures"`
	// Tasks: the practical task that closes each level.
	Tasks []CourseTask `json:"tasks"`
}

// authoredOrder reads the embedded curriculum once (it cannot change while running).
var authoredOrder = sync.OnceValues(func() (map[string]int, error) { return curriculum.AuthoredOrder(seed.Files) })

// courseDef is a course before the user's progress is applied.
type courseDef struct {
	id, kind, area, title, outcome string
	order                          []string
}

// courseBook is everything needed to build the user's courses once.
type courseBook struct {
	data     *store.TodayData
	locale   string
	selected string
	defs     []courseDef
	read     map[string]string // concept → the lecture the user opened last
	resume   map[string]learning.ResumeItem
}

// Courses lists the user's courses: their own first (newest first), then the areas.
func (s *Service) Courses(ctx context.Context, userID string) ([]CourseSummary, error) {
	book, err := s.loadCourses(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]CourseSummary, 0, len(book.defs))
	for _, d := range book.defs {
		out = append(out, book.detail(d).CourseSummary)
	}
	return out, nil
}

// Course is one course with its lectures (store.ErrNotFound when it is not the user's).
func (s *Service) Course(ctx context.Context, userID, id string) (CourseDetail, error) {
	book, err := s.loadCourses(ctx, userID)
	if err != nil {
		return CourseDetail{}, err
	}
	d, ok := book.find(id)
	if !ok {
		return CourseDetail{}, store.ErrNotFound
	}
	out := book.detail(d)
	if out.Tasks, err = s.tasksOf(ctx, userID, d, book.locale); err != nil {
		return CourseDetail{}, err
	}
	return out, nil
}

// coursePlace is where a concept is taught.
type coursePlace struct {
	id, title string
	number    int
}

// places maps each concept to its course: the current one when it teaches the
// concept, else the built-in one, else a course the user made.
func (b *courseBook) places() map[string]coursePlace {
	out := map[string]coursePlace{}
	rank := func(d courseDef) int {
		switch {
		case d.id == b.selected:
			return 2
		case d.kind == CourseArea:
			return 1
		}
		return 0
	}
	best := map[string]int{}
	for _, d := range b.defs {
		for i, id := range d.order {
			if have, ok := best[id]; !ok || rank(d) > have {
				best[id] = rank(d)
				out[id] = coursePlace{id: d.id, title: d.title, number: i + 1}
			}
		}
	}
	return out
}

// SelectCourse makes id the current course.
func (s *Service) SelectCourse(ctx context.Context, userID, id string) error {
	book, err := s.loadCourses(ctx, userID)
	if err != nil {
		return err
	}
	if _, ok := book.find(id); !ok {
		return store.ErrNotFound
	}
	return s.Store.SelectCourse(ctx, userID, id)
}

func (s *Service) loadCourses(ctx context.Context, userID string) (*courseBook, error) {
	data, err := s.Store.LoadToday(ctx, userID, s.now())
	if err != nil {
		return nil, err
	}
	book, err := s.courseBook(ctx, userID, data)
	if err != nil {
		return nil, err
	}
	if book.read, err = s.Store.LastReadLectures(ctx, userID); err != nil {
		return nil, err
	}
	return book, nil
}

func (s *Service) courseBook(ctx context.Context, userID string, data *store.TodayData) (*courseBook, error) {
	b := &courseBook{data: data, locale: s.Store.LocaleFor(ctx, userID), resume: map[string]learning.ResumeItem{}}
	for _, r := range data.Resume {
		if _, ok := b.resume[r.ConceptID]; !ok {
			b.resume[r.ConceptID] = r
		}
	}
	chapters, err := s.chapterCourses(ctx, userID, data)
	if err != nil {
		return nil, err
	}
	areas, err := areaCourses(data, b.locale, learning.FoundationsHidden(s.Store.ReaderLevelFor(ctx, userID)))
	if err != nil {
		return nil, err
	}
	b.defs = append(chapters, areas...)
	if b.selected, err = s.Store.SelectedCourse(ctx, userID); err != nil {
		return nil, err
	}
	if _, ok := b.find(b.selected); !ok {
		b.selected = b.startedCourse()
	}
	return b, nil
}

// chapterCourses are the chapters the user made, newest first, in their designed order.
func (s *Service) chapterCourses(ctx context.Context, userID string, data *store.TodayData) ([]courseDef, error) {
	chapters, err := s.Store.ListChapters(ctx, userID)
	if err != nil || len(chapters) == 0 {
		return nil, err
	}
	order, err := s.Store.ChapterConceptOrder(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]courseDef, 0, len(chapters))
	for _, ch := range chapters {
		ids := []string{}
		for _, id := range order[ch.ID] {
			if c, ok := data.Concepts[id]; ok && !c.Dismissed {
				ids = append(ids, id)
			}
		}
		if len(ids) > 0 {
			out = append(out, courseDef{id: CourseChapter + "-" + ch.ID, kind: CourseChapter, title: ch.Title, outcome: ch.Summary, order: ids})
		}
	}
	return out, nil
}

// areaCourses are the built-in courses. Foundations come first for readers who
// need them and last for the others.
func areaCourses(data *store.TodayData, locale string, hideFoundations bool) ([]courseDef, error) {
	authored, err := authoredOrder()
	if err != nil {
		return nil, fmt.Errorf("course order: %w", err)
	}
	byArea := map[string][]learning.TodayConcept{}
	for _, c := range data.Concepts {
		if !c.Private && !c.Proposed && !c.Dismissed {
			byArea[c.Area] = append(byArea[c.Area], c)
		}
	}
	areas := curriculum.Areas
	if hideFoundations {
		areas = append(append([]string{}, curriculum.ProposalAreas...), curriculum.AreaFoundations)
	}
	out := make([]courseDef, 0, len(areas))
	for _, a := range areas {
		if len(byArea[a]) == 0 {
			continue
		}
		out = append(out, courseDef{id: CourseArea + "-" + a, kind: CourseArea, area: a, title: curriculum.AreaTitleIn(a, locale),
			outcome: curriculum.AreaOutcomeIn(a, locale), order: learning.CourseOrder(byArea[a], data.Edges, authored)})
	}
	return out, nil
}

func (b *courseBook) find(id string) (courseDef, bool) {
	for _, d := range b.defs {
		if d.id == id {
			return d, true
		}
	}
	return courseDef{}, false
}

// done: read or known, or nothing left to learn in it.
func (b *courseBook) done(id string) bool {
	c := b.data.Concepts[id]
	return learning.IsDone(learning.NormalizeState(c.State)) || !c.HasPending
}

// startedCourse is the current course of someone who studied before courses
// existed: the area with the most lectures started ("" = nothing started yet).
func (b *courseBook) startedCourse() string {
	best, most := "", 0
	for _, d := range b.defs {
		n := 0
		for _, id := range d.order {
			if d.kind == CourseArea && learning.NormalizeState(b.data.Concepts[id].State) != learning.NotStarted {
				n++
			}
		}
		if n > most {
			best, most = d.id, n
		}
	}
	return best
}

// nextIn is the concept the course continues with: the lecture being read
// (not one opened by digging from another lecture), else the first one left.
func (b *courseBook) nextIn(d courseDef) string {
	in := map[string]bool{}
	for _, id := range d.order {
		in[id] = true
	}
	for _, r := range b.data.Resume {
		if in[r.ConceptID] && r.ParentLectureID == "" && !b.done(r.ConceptID) {
			return r.ConceptID
		}
	}
	for _, id := range d.order {
		if !b.done(id) {
			return id
		}
	}
	return ""
}

func (b *courseBook) detail(d courseDef) CourseDetail {
	next := b.nextIn(d)
	inCourse := make(map[string]bool, len(d.order))
	left := map[string]learning.TodayConcept{}
	for _, id := range d.order {
		inCourse[id] = true
		left[id] = b.data.Concepts[id]
	}
	out := CourseDetail{Lectures: make([]CourseLecture, 0, len(d.order)), CourseSummary: CourseSummary{
		ID: d.id, Kind: d.kind, Title: d.title, Outcome: d.outcome, Total: len(d.order), Current: d.id == b.selected,
		RemainingMinutes: learning.RemainingMinutes(left)}}
	for i, id := range d.order {
		l := b.lecture(id, i+1, next, inCourse)
		if l.State == courseDone {
			out.Done++
		}
		out.Lectures = append(out.Lectures, l)
		if id == next {
			out.Next = &l
		}
	}
	if d.kind == CourseArea {
		out.After = b.afterTitle(d.area)
	}
	return out
}

func (b *courseBook) lecture(id string, number int, next string, inCourse map[string]bool) CourseLecture {
	c := b.data.Concepts[id]
	l := CourseLecture{Number: number, ConceptID: id, Name: c.Name, Depth: c.Depth, State: courseTodo, Before: []CourseBefore{}}
	if b.done(id) {
		l.State, l.LectureID = courseDone, b.read[id]
		return l
	}
	if id == next {
		l.State = courseNow
	}
	l.MinutesLeft = learning.DefaultLectureMinutes
	if r, ok := b.resume[id]; ok {
		l.LectureID, l.Anchor, l.Percent, l.MinutesLeft = r.LectureID, r.Anchor, r.Percent, learning.ResumeMinutes(r)
	}
	for _, p := range learning.MissingBefore(id, inCourse, b.data.Concepts, b.data.Edges) {
		pc := b.data.Concepts[p]
		l.Before = append(l.Before, CourseBefore{ConceptID: p, Name: pc.Name, Course: curriculum.AreaTitleIn(pc.Area, b.locale)})
	}
	return l
}

// afterTitle names the course to take first, unless the user finished it.
func (b *courseBook) afterTitle(area string) string {
	after := learning.CourseAfter(area, b.data.Concepts, b.data.Edges)
	d, ok := b.find(CourseArea + "-" + after)
	if !ok {
		return ""
	}
	for _, id := range d.order {
		if !b.done(id) {
			return d.title
		}
	}
	return ""
}

// currentCourse is the course Today recommends from (nil = none chosen and nothing started).
func (s *Service) currentCourse(ctx context.Context, userID string, data *store.TodayData) (*learning.CourseInput, error) {
	book, err := s.courseBook(ctx, userID, data)
	if err != nil {
		return nil, err
	}
	d, ok := book.find(book.selected)
	if !ok {
		return nil, nil
	}
	return &learning.CourseInput{Title: strings.TrimSpace(d.title), Order: d.order}, nil
}
