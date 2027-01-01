package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// ListCourses handles GET /v1/courses — the user's own courses, then the built-in ones.
func (h *LearnHandler) ListCourses(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}
	list, err := h.Svc.Courses(r.Context(), userID)
	if err != nil {
		writeServiceError(w, r, "list courses", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"courses": list})
}

// GetCourse handles GET /v1/courses/{id} — the course with its lectures in order.
func (h *LearnHandler) GetCourse(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}
	course, err := h.Svc.Course(r.Context(), userID, chi.URLParam(r, "id"))
	if err != nil {
		writeServiceError(w, r, "course", err)
		return
	}
	writeJSON(w, http.StatusOK, course)
}

// SelectCourse handles PUT /v1/me/course {courseId} — '지금 이 코스로 바꾸기'.
func (h *LearnHandler) SelectCourse(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}
	var body struct {
		CourseID string `json:"courseId"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, r, http.StatusBadRequest, ErrorBadRequest, err.Error())
		return
	}
	if err := h.Svc.SelectCourse(r.Context(), userID, body.CourseID); err != nil {
		writeServiceError(w, r, "select course", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"courseId": body.CourseID})
}
