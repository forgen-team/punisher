package quality

import (
	"os"
	"testing"
	"time"

	"github.com/forgen-team/punisher/internal/lecture"
)

// The test binary stands in for the punisher binary as the child process.
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == CodeChildCommand {
		os.Exit(RunCodeChild(os.Stdin, os.Stdout))
	}
	os.Exit(m.Run())
}

func TestCodeThatEatsMemoryEndsOnlyTheChild(t *testing.T) {
	code := func(anchor, text string) lecture.Block {
		return lecture.Block{Type: lecture.BlockCode, Lang: "ts", Anchor: anchor, Text: text}
	}
	c := lecture.Content{Sections: []lecture.Section{{Blocks: []lecture.Block{
		code("ok", "console.log(1 + 1);"),
		code("big", "const a = new Float64Array(5e7).fill(1); console.log(a[3]);"),
		code("after", "console.log(3);"),
	}}}}
	start := time.Now()
	got := checkCodeIn(os.Args[0], c)
	if len(got) != 3 {
		t.Fatalf("results = %+v", got)
	}
	if got[0].Anchor != "ok" || got[0].Status != SQLRan || got[0].Output != "2\n" && got[0].Output != "2" {
		t.Errorf("finished block lost: %+v", got[0])
	}
	for i, anchor := range []string{"big", "after"} {
		if r := got[i+1]; r.Anchor != anchor || r.Status != SQLSkipped {
			t.Errorf("%s = %+v, want skipped", anchor, r)
		}
	}
	if d := time.Since(start); d > childTimeout+time.Second {
		t.Errorf("took %s", d)
	}
}

func TestChildAndInProcessResultsAreTheSame(t *testing.T) {
	c := lecture.Content{Sections: []lecture.Section{{Blocks: []lecture.Block{
		{Type: lecture.BlockCode, Lang: "ts", Anchor: "a", Text: "console.log(2);"},
		{Type: lecture.BlockLog, Text: "3"},
	}}}}
	want, got := CheckCode(c), checkCodeIn(os.Args[0], c)
	if len(got) != 1 || got[0] != want[0] || got[0].Status != SQLMismatch {
		t.Errorf("child %+v, in process %+v", got, want)
	}
}
