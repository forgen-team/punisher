package handlers

import (
	"net/http"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
)

// maxTaskNoteRunes bounds what the user writes about a practical task.
const maxTaskNoteRunes = 5000

// CurrentTrail handles GET /v1/me/trail — the path being dug ({"trail":null} = none).
func (h *LearnHandler) CurrentTrail(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}
	trail, err := h.Svc.CurrentTrail(r.Context(), userID)
	if err != nil {
		writeServiceError(w, r, "current trail", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"trail": trail})
}

// ReturnTo handles POST /v1/lectures/{id}/return {toLectureId} — back to a
// lecture on the trail (404 when it is not on it).
func (h *LearnHandler) ReturnTo(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}
	var body struct {
		ToLectureID string `json:"toLectureId"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, r, http.StatusBadRequest, ErrorBadRequest, err.Error())
		return
	}
	back, err := h.Svc.ReturnTo(r.Context(), userID, chi.URLParam(r, "id"), body.ToLectureID)
	if err != nil {
		writeServiceError(w, r, "return to lecture", err)
		return
	}
	writeJSON(w, http.StatusOK, back)
}

// HistoryByCourse handles GET /v1/me/history/courses.
func (h *LearnHandler) HistoryByCourse(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}
	list, err := h.Svc.HistoryByCourse(r.Context(), userID)
	if err != nil {
		writeServiceError(w, r, "history by course", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"courses": list})
}

// ConceptRecord handles GET /v1/me/history/concepts/{id} — how one lecture was studied.
func (h *LearnHandler) ConceptRecord(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}
	rec, err := h.Svc.ConceptRecord(r.Context(), userID, chi.URLParam(r, "id"))
	if err != nil {
		writeServiceError(w, r, "concept record", err)
		return
	}
	writeJSON(w, http.StatusOK, rec)
}

// SaveCourseTask handles PUT /v1/courses/{id}/tasks/{key} {note, done}.
func (h *LearnHandler) SaveCourseTask(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}
	var body struct {
		Note string `json:"note"`
		Done bool   `json:"done"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, r, http.StatusBadRequest, ErrorBadRequest, err.Error())
		return
	}
	if utf8.RuneCountInString(body.Note) > maxTaskNoteRunes {
		writeError(w, r, http.StatusBadRequest, ErrorBadRequest, "note max 5000 chars")
		return
	}
	if err := h.Svc.SaveCourseTask(r.Context(), userID, chi.URLParam(r, "id"), chi.URLParam(r, "key"), body.Note, body.Done); err != nil {
		writeServiceError(w, r, "save course task", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"key": chi.URLParam(r, "key"), "done": body.Done})
}
