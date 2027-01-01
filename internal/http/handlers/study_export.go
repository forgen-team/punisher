package handlers

import (
	"net/http"
	"strings"
	"time"

	"github.com/forgen-team/punisher/internal/store"
)

// StudyExportHandler serves the study records export (for note apps such as Obsidian).
type StudyExportHandler struct {
	Store store.StudyExporter
}

// Records handles GET /v1/export/study-records[?tz=Asia/Seoul]: one record per concept the user touched,
// with lectures, notes, answered questions, misconceptions, review cards and objective levels.
// tz decides the local days (default UTC).
func (h *StudyExportHandler) Records(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}
	loc := time.UTC
	if tz := strings.TrimSpace(r.URL.Query().Get("tz")); tz != "" {
		l, err := time.LoadLocation(tz)
		if err != nil {
			writeError(w, r, http.StatusBadRequest, ErrorBadRequest, "tz must be an IANA time zone")
			return
		}
		loc = l
	}
	recs, err := h.Store.StudyRecords(r.Context(), userID, loc)
	if err != nil {
		writeServiceError(w, r, "study records", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"records": recs})
}
