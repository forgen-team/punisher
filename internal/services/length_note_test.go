package services

import (
	"context"
	"strings"
	"testing"

	"github.com/forgen-team/punisher/internal/lecture"
)

func contentOfMinutes(n int) lecture.Content {
	return lecture.Content{Sections: []lecture.Section{{Blocks: []lecture.Block{
		{Type: lecture.BlockMarkdown, Text: strings.Repeat("가", n*600)}}}}}
}

func TestRewriteKnowsHowMuchItMayAdd(t *testing.T) {
	if n := lengthNote(contentOfMinutes(22)); !strings.Contains(n, "22분") || !strings.Contains(n, "1800자 이내") {
		t.Errorf("room left: %s", n)
	}
	if n := lengthNote(contentOfMinutes(28)); !strings.Contains(n, "2400자 이상 줄입니다") {
		t.Errorf("too long: %s", n)
	}
	var notes []string
	f := LoopFuncs{
		Generate: func(_ context.Context, rev Revision) (string, error) {
			notes = append(notes, rev.Notes)
			return "draft", nil
		},
		Parse: func(string) (lecture.Content, []lecture.Issue, error) { return contentOfMinutes(22), nil, nil },
		Review: func(context.Context, string) (ReviewOutcome, error) {
			return ReviewOutcome{Verdict: "fail", Issues: []ReviewIssue{{Severity: "major", Gate: GateBlocking, Kind: "factual_error", Message: "틀림", Confidence: 1, ReaderImpact: "x"}}}, nil
		},
	}
	if _, err := RunReviewLoop(context.Background(), 2, f); err != nil || len(notes) != 2 || !strings.Contains(notes[1], "분량(반드시 지킬 것)") {
		t.Fatalf("the last rewrite must get the limit too: %v %q", err, notes)
	}
}
