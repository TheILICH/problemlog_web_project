package api

import (
	"net/http"
	"strings"
	"time"

	"problemlog/internal/store"
)

var validVerdicts = map[string]bool{"AC": true, "WA": true, "TLE": true, "MLE": true, "RE": true, "CE": true}

type attemptRequest struct {
	Verdict     string     `json:"verdict"`
	Minutes     int        `json:"minutes"`
	AttemptedAt *time.Time `json:"attempted_at"`
}

func (s *Server) addAttempt(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var req attemptRequest
	if !decodeJSON(w, r, &req) {
		return
	}

	verdict := strings.ToUpper(strings.TrimSpace(req.Verdict))
	if !validVerdicts[verdict] {
		writeError(w, http.StatusBadRequest, "verdict must be one of: AC, WA, TLE, MLE, RE, CE")
		return
	}
	if req.Minutes < 0 || req.Minutes > 1440 {
		writeError(w, http.StatusBadRequest, "minutes must be between 0 and 1440")
		return
	}
	if req.AttemptedAt != nil && req.AttemptedAt.After(time.Now().Add(time.Minute)) {
		writeError(w, http.StatusBadRequest, "attempted_at can not be in the future")
		return
	}

	res, err := s.store.AddAttempt(r.Context(), currentUser(r), id, store.NewAttempt{
		Verdict:     verdict,
		Minutes:     req.Minutes,
		AttemptedAt: req.AttemptedAt,
	})
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

func (s *Server) listAttempts(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	attempts, err := s.store.ListAttempts(r.Context(), currentUser(r), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, attempts)
}

func (s *Server) deleteAttempt(w http.ResponseWriter, r *http.Request) {
	problemID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	attemptID, ok := pathID(w, r, "attemptId")
	if !ok {
		return
	}
	if err := s.store.DeleteAttempt(r.Context(), currentUser(r), problemID, attemptID); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
