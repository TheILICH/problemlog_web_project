package api

import (
	"net/http"
	"net/url"
	"strings"

	"problemlog/internal/store"
)

var validTagSorts = map[string]bool{
	"":              true,
	"name":          true,
	"problem_count": true,
	"created_at":    true,
}

func parseTagFilter(w http.ResponseWriter, q url.Values) (store.TagFilter, bool) {
	f := store.TagFilter{
		Search: strings.TrimSpace(q.Get("q")),
		Sort:   strings.ToLower(strings.TrimSpace(q.Get("sort"))),
	}
	if len(f.Search) > 100 {
		writeError(w, http.StatusBadRequest, "q must be at most 100 characters")
		return f, false
	}
	if !validTagSorts[f.Sort] {
		writeError(w, http.StatusBadRequest, "sort must be one of: name, problem_count, created_at")
		return f, false
	}
	defaultOrder := "asc"
	if f.Sort == "problem_count" || f.Sort == "created_at" {
		defaultOrder = "desc"
	}
	var ok bool
	if f.Order, ok = parseOrder(w, q.Get("order"), defaultOrder); !ok {
		return f, false
	}
	if f.Page, f.Limit, ok = parsePagination(w, q, 12); !ok {
		return f, false
	}
	return f, true
}

func (s *Server) listTags(w http.ResponseWriter, r *http.Request) {
	f, ok := parseTagFilter(w, r.URL.Query())
	if !ok {
		return
	}
	page, err := s.store.ListTags(r.Context(), f)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, page)
}

type createTagRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (s *Server) createTag(w http.ResponseWriter, r *http.Request) {
	var req createTagRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	name, msg := normalizeTagName(req.Name)
	if msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	desc := strings.TrimSpace(req.Description)
	if len(desc) > 200 {
		writeError(w, http.StatusBadRequest, "description must be at most 200 characters")
		return
	}

	t, err := s.store.CreateTag(r.Context(), store.NewTag{Name: name, Description: desc})
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, t)
}

func (s *Server) getTag(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	t, err := s.store.GetTag(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

type patchTagRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
}

func (s *Server) patchTag(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var req patchTagRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.Name == nil && req.Description == nil {
		writeError(w, http.StatusBadRequest, "send at least one field: name, description")
		return
	}

	var patch store.TagPatch
	if req.Name != nil {
		name, msg := normalizeTagName(*req.Name)
		if msg != "" {
			writeError(w, http.StatusBadRequest, msg)
			return
		}
		patch.Name = &name
	}
	if req.Description != nil {
		d := strings.TrimSpace(*req.Description)
		if len(d) > 200 {
			writeError(w, http.StatusBadRequest, "description must be at most 200 characters")
			return
		}
		patch.Description = &d
	}

	t, err := s.store.UpdateTag(r.Context(), id, patch)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (s *Server) deleteTag(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	if err := s.store.DeleteTag(r.Context(), id); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) listTagProblems(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	f, ok := parseProblemFilter(w, r.URL.Query())
	if !ok {
		return
	}
	page, err := s.store.ListTagProblems(r.Context(), currentUser(r), id, f)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, page)
}

func (s *Server) listProblemTags(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	tags, err := s.store.ListProblemTags(r.Context(), currentUser(r), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tags)
}

func (s *Server) attachTag(w http.ResponseWriter, r *http.Request) {
	problemID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	tagID, ok := pathID(w, r, "tagId")
	if !ok {
		return
	}
	p, err := s.store.AttachTag(r.Context(), currentUser(r), problemID, tagID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) detachTag(w http.ResponseWriter, r *http.Request) {
	problemID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	tagID, ok := pathID(w, r, "tagId")
	if !ok {
		return
	}
	if err := s.store.DetachTag(r.Context(), currentUser(r), problemID, tagID); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
