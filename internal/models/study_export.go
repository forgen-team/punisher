package models

import "time"

// StudyRecord is everything the user did on one concept, for exporting study
// notes to another tool (GET /v1/export/study-records). Only concepts the user
// touched are included: a concept state, lecture progress, a note, an answered
// question, a misconception, a review card or checked objectives.
type StudyRecord struct {
	ConceptID  string             `json:"conceptId"`
	Name       string             `json:"name"`
	Area       string             `json:"area"`
	AreaTitle  string             `json:"areaTitle"`
	Summary    string             `json:"summary"`
	Depth      int                `json:"depth"`
	State      string             `json:"state"` // not_started | in_progress | completed | known | ""
	Objectives []ObjectiveMastery `json:"objectives"`

	Lectures       []StudyRecordLecture       `json:"lectures"`
	Notes          []StudyRecordNote          `json:"notes"`
	Inquiries      []StudyRecordInquiry       `json:"inquiries"`
	Misconceptions []StudyRecordMisconception `json:"misconceptions"`
	Cards          []StudyRecordCard          `json:"cards"`

	FirstAt *time.Time `json:"firstAt,omitempty"`
	LastAt  *time.Time `json:"lastAt,omitempty"`
	// Days are the local dates (YYYY-MM-DD, in the requested time zone) with any activity, oldest first.
	Days []string `json:"days"`
}

type StudyRecordLecture struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	Percent     int        `json:"percent"`
	StartedAt   time.Time  `json:"startedAt"`
	LastSeenAt  time.Time  `json:"lastSeenAt"`
	CompletedAt *time.Time `json:"completedAt,omitempty"`
}

type StudyRecordNote struct {
	Kind      string    `json:"kind"` // note | highlight
	Quote     string    `json:"quote"`
	Body      string    `json:"body"`
	LectureID string    `json:"lectureId,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

type StudyRecordInquiry struct {
	ID         string    `json:"id"`
	Question   string    `json:"question"`
	Title      string    `json:"title"`
	AnsweredAt time.Time `json:"answeredAt"`
}

type StudyRecordMisconception struct {
	Text       string     `json:"text"`
	Status     string     `json:"status"`
	CreatedAt  time.Time  `json:"createdAt"`
	ResolvedAt *time.Time `json:"resolvedAt,omitempty"`
}

type StudyRecordCard struct {
	Question     string     `json:"question"`
	Answer       string     `json:"answer"`
	Reps         int        `json:"reps"`
	NextReviewAt *time.Time `json:"nextReviewAt,omitempty"`
	SourceURL    string     `json:"sourceUrl,omitempty"`
	CreatedAt    time.Time  `json:"createdAt"`
}
