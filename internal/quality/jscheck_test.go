package quality

import (
	"strings"
	"testing"
	"time"

	"github.com/forgen-team/punisher/internal/lecture"
)

func TestCheckJS(t *testing.T) {
	cases := []struct{ name, code, shown, status string }{
		{"same output", "const xs: number[] = [1, 2];\nconsole.log(`sum=${xs.reduce((a, b) => a + b, 0)}`);", "sum=3", SQLMatch},
		{"command line above the output", "console.log(1 + 1)", "$ npx tsx a.ts\n2", SQLMatch},
		{"wrong output", "console.log((0.1 + 0.2).toFixed(2))", "0.31", SQLMismatch},
		{"missing line", "console.log('a'); console.log('b')", "a", SQLMismatch},
		{"objects as Node prints them", "console.log({ a: 1, 'b-c': ['x', null] }, [])", "{ a: 1, 'b-c': [ 'x', null ] } []", SQLMatch},
		{"class instance", "class P { constructor(public x: number) {} }\nconsole.log(new P(1))", "P { x: 1 }", SQLMatch},
		{"microtasks before timers", "setTimeout(() => console.log('timer'), 0);\nPromise.resolve().then(() => console.log('micro'));\nconsole.log('sync');", "sync\nmicro\ntimer", SQLMatch},
		{"timers by time", "const wait = (ms: number) => new Promise((r) => setTimeout(r, ms));\nawait Promise.all([wait(30).then(() => console.log('b')), wait(10).then(() => console.log('a'))]);", "a\nb", SQLMatch},
		{"generics, enum, export", "export enum E { A = 1 }\nexport function id<T>(x: T): T { return x }\nconsole.log(id<number>(E.A))", "1", SQLMatch},
		{"own error shown", "throw new Error('stock is negative')", "Error: stock is negative", SQLMatch},
		{"own error hidden", "console.log('start'); throw new Error('boom')", "start", SQLMismatch},
		{"no output block", "console.log(1)", "", SQLRan},
		{"abridged output", "for (let i = 0; i < 9; i++) console.log(i)", "0\n1\n...", SQLSkipped},
		{"package", "import { Kafka } from 'kafkajs';\nconsole.log(1)", "2", SQLSkipped},
		{"random", "console.log(Math.random())", "0.5", SQLSkipped},
		{"name from another block", "console.log(total)", "3", SQLSkipped},
		{"engine-worded message", "try { null.x } catch (e) { console.log(e.message) }", "Cannot read properties of null (reading 'x')", SQLSkipped},
		{"map", "console.log(new Map([['a', 1]]))", "Map(1) { 'a' => 1 }", SQLSkipped},
		{"does not compile", "const x = ;", "1", SQLSkipped},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := checkJS(c.code, c.shown, c.shown != "", time.Now().Add(jsTimeout))
			if r.Status != c.status {
				t.Fatalf("status = %s (%s), want %s; output %q", r.Status, r.Reason, c.status, r.Output)
			}
		})
	}
}

// A lecture's code can never hang the check or reach the machine.
func TestCheckJSIsBounded(t *testing.T) {
	for _, code := range []string{"while (true) {}", "setInterval(() => {}, 1)", "const f = () => f(); f()", "for (;;) console.log('x'.repeat(1000))"} {
		start := time.Now()
		if r := checkJS(code, "x", true, start.Add(200*time.Millisecond)); r.Status != SQLSkipped {
			t.Errorf("%s: %+v", code, r)
		}
		if d := time.Since(start); d > 2*time.Second {
			t.Errorf("%s ran for %s", code, d)
		}
	}
}

func TestCodeRuleReportsTheRealOutput(t *testing.T) {
	c := lecture.Content{Sections: []lecture.Section{{Blocks: []lecture.Block{
		{Type: lecture.BlockCode, Lang: "ts", Anchor: "walkthrough-1", Text: "console.log(2 ** 10)"},
		{Type: lecture.BlockPause, Anchor: "walkthrough-2", Text: "?"},
		{Type: lecture.BlockLog, Anchor: "walkthrough-3", Text: "1000"},
	}}}}
	r := Check(c, Context{}).Rule("G24")
	if r.Status != Fail || !strings.Contains(r.Detail, "walkthrough-1") || !strings.Contains(r.Detail, "1024") {
		t.Fatalf("%+v", r)
	}
}
