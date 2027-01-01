package lecture

import "testing"

func TestUnquoteKeepsQuotesOfTheText(t *testing.T) {
	for in, want := range map[string]string{
		`"상황"`:       `상황`,
		`상황`:         `상황`,
		`"결제 실패"였는데`: `"결제 실패"였는데`,
		`"A"와 "B"`:   `"A"와 "B"`,
		`그는 "예"`:     `그는 "예"`,
		`"`:          `"`,
	} {
		if got := unquote(in); got != want {
			t.Errorf("unquote(%s) = %s, want %s", in, got, want)
		}
	}
	if got := parseAttrs(`situation_question minutes=2 title="결제 실패"였는데 두 번`)["title"]; got != `"결제 실패"였는데 두 번` {
		t.Errorf("title = %s", got)
	}
}
