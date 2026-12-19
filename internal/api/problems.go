package api

import (
	"net/http"
	"net/url"
	"strings"

	"problemlog/internal/store"
)

var validProblemSorts = map[string]bool{
	"":            true,
	"created_at":  true,
	"updated_at":  true,
	"rating":      true,
	"title":       true,
	"external_id": true,
	"status":      true,
	"id":          true,
}

func parseProblemFilter(w http.ResponseWriter, q url.Values) (store.ProblemFilter, bool) {
	f := store.ProblemFilter{
		Search: strings.TrimSpace(q.Get("q")),
		Tag:    strings.ToLower(strings.TrimSpace(q.Get("tag"))),
		Status: strings.ToLower(strings.TrimSpace(q.Get("status"))),
		Sort:   strings.ToLower(strings.TrimSpace(q.Get("sort"))),
	}
	if len(f.Search) > 100 {
		writeError(w, http.StatusBadRequest, "q must be at most 100 characters")
		return f, false
	}
	if f.Status != "" && !validStatus(f.Status) {
		writeError(w, http.StatusBadRequest, "status must be one of: todo, attempted, solved")
		return f, false
	}
	if !validProblemSorts[f.Sort] {
		writeError(w, http.StatusBadRequest, "sort must be one of: created_at, updated_at, rating, title, external_id, status, id")
		return f, false
	}
	var ok bool
	if f.Order, ok = parseOrder(w, q.Get("order"), "desc"); !ok {
		return f, false
	}
	if f.Page, f.Limit, ok = parsePagination(w, q, 10); !ok {
		return f, false
	}
	if f.MinRating, ok = intParam(w, q.Get("min_rating"), "min_rating"); !ok {
		return f, false
	}
	if f.MaxRating, ok = intParam(w, q.Get("max_rating"), "max_rating"); !ok {
		return f, false
	}
	if f.MinRating != nil && f.MaxRating != nil && *f.MinRating > *f.MaxRating {
		writeError(w, http.StatusBadRequest, "min_rating must not be greater than max_rating")
		return f, false
	}
	return f, true
}

func (s *Server) listProblems(w http.ResponseWriter, r *http.Request) {
	f, ok := parseProblemFilter(w, r.URL.Query())
	if !ok {
		return
	}
	page, err := s.store.ListProblems(r.Context(), currentUser(r), f)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, page)
}

type createProblemRequest struct {
	Platform   string   `json:"platform"`
	ExternalID string   `json:"external_id"`
	Title      string   `json:"title"`
	Rating     *int     `json:"rating"`
	Tags       []string `json:"tags"`
	Notes      string   `json:"notes"`
}

func problemInput(req createProblemRequest) (store.NewProblem, string) {
	in := store.NewProblem{
		Platform:   strings.ToLower(strings.TrimSpace(req.Platform)),
		ExternalID: strings.TrimSpace(req.ExternalID),
		Title:      strings.TrimSpace(req.Title),
		Rating:     req.Rating,
		Notes:      strings.TrimSpace(req.Notes),
	}
	if in.Platform == "" {
		in.Platform = "codeforces"
	}

	switch {
	case in.ExternalID == "":
        return in, "external_id is required (for example \"4A\")"
	case len(in.ExternalID) > 50:
		return in, "external_id must be at most 50 characters"
	case in.Title == "":
		return in, "title is required"
	case len(in.Title) > 200:
		return in, "title must be at most 200 characters"
	case len(in.Platform) > 30:
		return in, "platform must be at most 30 characters"
	case len(in.Notes) > 2000:
		return in, "notes must be at most 2000 characters"
	}
	if msg := validateRating(in.Rating); msg != "" {
		return in, msg
	}
	tags, msg := normalizeTags(req.Tags)
	if msg != "" {
		return in, msg
	}
	in.Tags = tags
	return in, ""
}

func (s *Server) createProblem(w http.ResponseWriter, r *http.Request) {
	var req createProblemRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	in, msg := problemInput(req)
	if msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	p, err := s.store.CreateProblem(r.Context(), currentUser(r), in)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

func (s *Server) getProblem(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	p, err := s.store.GetProblem(r.Context(), currentUser(r), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

type putProblemRequest struct {
	createProblemRequest
	Status string `json:"status"`
}

func (s *Server) putProblem(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var req putProblemRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	in, msg := problemInput(req.createProblemRequest)
	if msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	in.Status = strings.ToLower(strings.TrimSpace(req.Status))
	if !validStatus(in.Status) {
		writeError(w, http.StatusBadRequest, "status is required: todo, attempted or solved")
		return
	}
	p, err := s.store.ReplaceProblem(r.Context(), currentUser(r), id, in)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

type patchProblemRequest struct {
	Title  *string   `json:"title"`
	Rating *int      `json:"rating"`
	Tags   *[]string `json:"tags"`
	Status *string   `json:"status"`
	Notes  *string   `json:"notes"`
}

func (s *Server) patchProblem(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var req patchProblemRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if req == (patchProblemRequest{}) {
		writeError(w, http.StatusBadRequest, "send at least one field: title, rating, tags, status, notes")
		return
	}

	patch := store.ProblemPatch{Rating: req.Rating}
	if req.Title != nil {
		t := strings.TrimSpace(*req.Title)
		if t == "" || len(t) > 200 {
			writeError(w, http.StatusBadRequest, "title must be 1-200 characters")
			return
		}
		patch.Title = &t
	}
	if req.Notes != nil {
		n := strings.TrimSpace(*req.Notes)
		if len(n) > 2000 {
			writeError(w, http.StatusBadRequest, "notes must be at most 2000 characters")
			return
		}
		patch.Notes = &n
	}
	if req.Status != nil {
		st := strings.ToLower(strings.TrimSpace(*req.Status))
		if !validStatus(st) {
			writeError(w, http.StatusBadRequest, "status must be one of: todo, attempted, solved")
			return
		}
		patch.Status = &st
	}
	if msg := validateRating(req.Rating); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	if req.Tags != nil {
		tags, msg := normalizeTags(*req.Tags)
		if msg != "" {
			writeError(w, http.StatusBadRequest, msg)
			return
		}
		patch.Tags = &tags
	}

	p, err := s.store.UpdateProblem(r.Context(), currentUser(r), id, patch)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) deleteProblem(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	if err := s.store.DeleteProblem(r.Context(), currentUser(r), id); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
