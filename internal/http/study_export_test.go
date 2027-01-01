package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestStudyRecordsRoute(t *testing.T) {
	h := newCardRouter(t, nil)
	req := httptest.NewRequest(http.MethodGet, "/v1/export/study-records?tz=Asia/Seoul", nil)
	req.Host = "127.0.0.1:4710"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var body struct {
		Records []json.RawMessage `json:"records"`
	}
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &body) != nil || body.Records == nil {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	if code, _ := send(t, h, http.MethodGet, "/v1/export/study-records?tz=Mars/Base", "", nil); code != http.StatusBadRequest {
		t.Fatalf("bad tz: %d", code)
	}
}
