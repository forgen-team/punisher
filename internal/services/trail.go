package services

import (
	"context"
	"time"

	"github.com/forgen-team/punisher/internal/learning"
	"github.com/forgen-team/punisher/internal/store"
)

// TrailStep is one lecture on the way from the first lecture to where the learner is.
type TrailStep struct {
	LectureID string `json:"lectureId"`
	ConceptID string `json:"conceptId"`
	Name      string `json:"name"`
	// Anchor: the spot the learner left this lecture at.
	Anchor string `json:"anchor,omitempty"`
	// Course / Number: its place in a course ("" / 0 = in none).
	Course    string `json:"course,omitempty"`
	Number    int    `json:"number,omitempty"`
	Completed bool   `json:"completed"`
}

// Trail is the path the learner is digging: Steps lead to Here.
type Trail struct {
	Steps []TrailStep `json:"steps"`
	Here  TrailStep   `json:"here"`
}

// TrailReturn is where "돌아가기" lands.
type TrailReturn struct {
	LectureID string `json:"lectureId"`
	Anchor    string `json:"anchor"`
	// Visited: the lectures the learner comes back from, in the order they were opened.
	Visited []string `json:"visited"`
}

// studyLog is everything the user read and how they got there.
type studyLog struct {
	edges    []learning.DigEdge
	lectures []store.StudiedLecture
	byID     map[string]store.StudiedLecture
}

func (s *Service) loadStudyLog(ctx context.Context, userID string) (*studyLog, error) {
	edges, err := s.Store.DigEdges(ctx, userID)
	if err != nil {
		return nil, err
	}
	lectures, err := s.Store.StudiedLectures(ctx, userID)
	if err != nil {
		return nil, err
	}
	log := &studyLog{edges: edges, lectures: lectures, byID: make(map[string]store.StudiedLecture, len(lectures))}
	for _, l := range lectures {
		log.byID[l.ID] = l
	}
	return log, nil
}

// lastActive is the lecture the user was in most recently ("" = none). Opening
// a lecture by digging counts even before it is scrolled.
func (g *studyLog) lastActive() string {
	best, at := "", time.Time{}
	for _, l := range g.lectures {
		if l.LastSeenAt != nil && !l.Dismissed && l.LastSeenAt.After(at) {
			best, at = l.ID, *l.LastSeenAt
		}
	}
	for _, e := range g.edges { // oldest first: on a tie the later dig wins
		if l, ok := g.byID[e.ChildID]; ok && !l.Dismissed && e.ClosedAt == nil && !e.Regenerated && !e.LastAt.Before(at) {
			best, at = e.ChildID, e.LastAt
		}
	}
	return best
}

// LectureTrail is the open path to a lecture (nil = it was not opened by digging).
func (s *Service) LectureTrail(ctx context.Context, userID, lectureID string) (*Trail, error) {
	log, err := s.loadStudyLog(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.trailTo(ctx, userID, log, lectureID)
}

// CurrentTrail is the path the learner was digging when they left the app (nil = none).
func (s *Service) CurrentTrail(ctx context.Context, userID string) (*Trail, error) {
	log, err := s.loadStudyLog(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.trailTo(ctx, userID, log, log.lastActive())
}

func (s *Service) trailTo(ctx context.Context, userID string, log *studyLog, lectureID string) (*Trail, error) {
	edges := learning.Trail(log.edges, lectureID)
	if len(edges) == 0 {
		return nil, nil
	}
	book, err := s.loadCourses(ctx, userID)
	if err != nil {
		return nil, err
	}
	places := book.places()
	step := func(id, anchor string) TrailStep {
		l := log.byID[id]
		p := places[l.ConceptID]
		return TrailStep{LectureID: id, ConceptID: l.ConceptID, Name: l.ConceptName, Anchor: anchor,
			Course: p.title, Number: p.number, Completed: l.CompletedAt != nil}
	}
	t := &Trail{Steps: make([]TrailStep, 0, len(edges)), Here: step(lectureID, log.byID[lectureID].Anchor)}
	for _, e := range edges {
		t.Steps = append(t.Steps, step(e.ParentID, e.Anchor))
	}
	return t, nil
}

// ReturnTo goes back from lectureID to a lecture on its trail: one level or
// all the way. store.ErrNotFound when target is not on the trail.
func (s *Service) ReturnTo(ctx context.Context, userID, lectureID, target string) (TrailReturn, error) {
	log, err := s.loadStudyLog(ctx, userID)
	if err != nil {
		return TrailReturn{}, err
	}
	closing, back, ok := learning.TrailBackTo(learning.Trail(log.edges, lectureID), target)
	if !ok {
		return TrailReturn{}, store.ErrNotFound
	}
	if err := s.Store.CloseDigs(ctx, userID, closing); err != nil {
		return TrailReturn{}, err
	}
	out := TrailReturn{LectureID: target, Anchor: back.Anchor, Visited: []string{}}
	for _, e := range closing {
		out.Visited = append(out.Visited, log.byID[e.ChildID].ConceptName)
	}
	return out, nil
}

// digBack reports whether childID is already on the trail to parentID: opening
// it again is going back up, so the levels in between are closed.
func (s *Service) digBack(ctx context.Context, userID, parentID, childID string) (bool, error) {
	if childID == "" {
		return false, nil
	}
	edges, err := s.Store.DigEdges(ctx, userID)
	if err != nil {
		return false, err
	}
	closing, _, ok := learning.TrailBackTo(learning.Trail(edges, parentID), childID)
	if !ok {
		return false, nil
	}
	return true, s.Store.CloseDigs(ctx, userID, closing)
}

// learnedLecture is the lecture to open when digging into a concept with
// nothing left to learn: the one the user read last ("" = none).
func (s *Service) learnedLecture(ctx context.Context, userID, conceptID string) (string, error) {
	read, err := s.Store.LastReadLectures(ctx, userID)
	if err != nil {
		return "", err
	}
	return read[conceptID], nil
}
