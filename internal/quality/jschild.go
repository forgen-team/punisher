package quality

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"runtime"
	"runtime/metrics"
	"time"

	"github.com/forgen-team/punisher/internal/lecture"
)

// CodeChildCommand is the hidden subcommand that runs a lecture's code. The
// code is written by a model and may ask for any amount of memory; in the
// server process that ends the whole app (Witems container: 256 MB).
const CodeChildCommand = "check-code"

const (
	childMaxHeap = 96 << 20
	// childTimeout leaves room for the process start on a slow machine.
	childTimeout = jsTimeout + 6*time.Second
	childMemExit = 3
)

// checkCode is how the rubric runs code: in this process until RunCodeIn.
var checkCode = CheckCode

// RunCodeIn makes the rubric run code in a child process of exe. Call it once at start.
func RunCodeIn(exe string) {
	checkCode = func(c lecture.Content) []CodeResult { return checkCodeIn(exe, c) }
}

// checkCodeIn returns the child's results; blocks it did not get to are skipped.
func checkCodeIn(exe string, c lecture.Content) []CodeResult {
	var anchors []string
	for _, s := range c.Sections {
		for _, b := range s.Blocks {
			if b.Type == lecture.BlockCode && isJSLang(b.Lang) {
				anchors = append(anchors, b.Anchor)
			}
		}
	}
	if len(anchors) == 0 {
		return nil
	}
	out, err := runCodeChild(exe, c)
	if err != nil {
		log.Printf("[quality] code examples: %v (%d of %d checked)", err, len(out), len(anchors))
	}
	for i := len(out); i < len(anchors); i++ {
		out = append(out, CodeResult{Anchor: anchors[i], Status: SQLSkipped, Reason: "시간·크기 제한"})
	}
	return out
}

func runCodeChild(exe string, c lecture.Content) ([]CodeResult, error) {
	in, err := json.Marshal(c)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), childTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, CodeChildCommand)
	cmd.Env = []string{"GOMAXPROCS=2"} // none of the server's environment (tokens)
	cmd.Stdin = bytes.NewReader(in)
	stdout, runErr := cmd.Output()
	var out []CodeResult
	dec := json.NewDecoder(bytes.NewReader(stdout))
	for {
		var r CodeResult
		err := dec.Decode(&r)
		if errors.Is(err, io.EOF) {
			return out, runErr
		}
		if err != nil {
			return out, errors.Join(runErr, err)
		}
		out = append(out, r)
	}
}

// RunCodeChild is the child process: a lecture on in, one result per line on out.
func RunCodeChild(in io.Reader, out io.Writer) int {
	if runtime.GOOS == "linux" {
		// If memory runs out before the watchdog acts, the kernel ends this process, not the server.
		if err := os.WriteFile("/proc/self/oom_score_adj", []byte("1000"), 0); err != nil {
			fmt.Fprintln(os.Stderr, "oom_score_adj:", err)
		}
	}
	go exitOverHeap(childMaxHeap)
	var c lecture.Content
	if err := json.NewDecoder(in).Decode(&c); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	enc := json.NewEncoder(out)
	code := 0
	eachCode(c, func(r CodeResult) {
		if err := enc.Encode(r); err != nil {
			code = 1
		}
	})
	return code
}

func exitOverHeap(limit uint64) {
	heap := []metrics.Sample{{Name: "/memory/classes/heap/objects:bytes"}}
	for range time.Tick(5 * time.Millisecond) {
		if metrics.Read(heap); heap[0].Value.Uint64() > limit {
			os.Exit(childMemExit)
		}
	}
}
