package i18n

import (
	"reflect"
	"strings"
	"testing"
)

func TestReasonCodesRoundTrip(t *testing.T) {
	for code := range reasonKo {
		if got := ReasonCodes([]string{ReasonKo(code)}); !reflect.DeepEqual(got, []string{code}) {
			t.Fatalf("%s: %v", code, got)
		}
	}
	if got := ReasonCodes([]string{ReasonKo(ReasonFormat), "모델이 쓴 사유"}); got != nil {
		t.Fatalf("an unknown text must leave the codes out: %v", got)
	}
	if got := ReviewReasonCode("unknown_kind"); got != ReasonReview {
		t.Fatalf("unknown kind: %s", got)
	}
}

func TestFlagReasonCodes(t *testing.T) {
	stored := ReasonKo("review.factual_error") + FlagReasonSeparator + ReasonKo(ReasonVolume)
	if got := FlagReasonCodes(stored); !reflect.DeepEqual(got, []string{"review.factual_error", ReasonVolume}) {
		t.Fatalf("codes: %v", got)
	}
	if FlagReasonCodes("") != nil {
		t.Fatal("empty flag reason")
	}
}

func TestReasonKoUsesHaeyo(t *testing.T) {
	for code, text := range reasonKo {
		if strings.Contains(text, "니다") {
			t.Fatalf("%s: 해요체가 아니다: %q", code, text)
		}
	}
}

// The default provider's failures say "AI", not the product name; texts stored
// before the rewording (합쇼체, Claude) still map back to their codes.
func TestClaudeFailuresSayAI(t *testing.T) {
	for _, code := range []string{ReasonClaudeFailed, ReasonClaudeDailyCap, ReasonClaudeTimeout} {
		if text := ReasonKo(code); strings.Contains(text, "Claude") || !strings.Contains(text, "AI") {
			t.Fatalf("%s: %q", code, text)
		}
	}
	if got := ReasonCodes([]string{"Claude 호출에 실패했습니다. 잠시 후 다시 시도해 주세요."}); !reflect.DeepEqual(got, []string{ReasonClaudeFailed}) {
		t.Fatalf("legacy text: %v", got)
	}
}
