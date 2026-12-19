package api

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"problemlog/internal/auth"
	"problemlog/internal/store"
)

type credentialsRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type authResponse struct {
	Token     string     `json:"token"`
	ExpiresAt time.Time  `json:"expires_at"`
	User      store.User `json:"user"`
}

func (s *Server) writeAuth(w http.ResponseWriter, status int, u store.User) {
	token, exp, err := s.tokens.Issue(u.ID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, status, authResponse{Token: token, ExpiresAt: exp, User: u})
}

func (s *Server) signup(w http.ResponseWriter, r *http.Request) {
	var req credentialsRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	username, msg := normalizeUsername(req.Username)
	if msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	if msg := validatePassword(req.Password); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	u, err := s.store.CreateUser(r.Context(), username, hash)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	s.writeAuth(w, http.StatusCreated, u)
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var req credentialsRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	username := strings.ToLower(strings.TrimSpace(req.Username))
	if username == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "username and password are required")
		return
	}
	id, hash, err := s.store.GetCredentials(r.Context(), username)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		writeStoreError(w, err)
		return
	}
	// same message for unknown user and wrong password, so usernames can not be guessed
	if err != nil || !auth.CheckPassword(hash, req.Password) {
		writeError(w, http.StatusUnauthorized, "invalid username or password")
		return
	}
	u, err := s.store.GetUser(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	s.writeAuth(w, http.StatusOK, u)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	ac := currentAuth(r)
	if err := s.store.RevokeToken(r.Context(), ac.tokenHash, ac.expiresAt); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) getMe(w http.ResponseWriter, r *http.Request) {
	u, err := s.store.GetUser(r.Context(), currentUser(r))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, u)
}

type patchMeRequest struct {
	Username *string `json:"username"`
}

func (s *Server) patchMe(w http.ResponseWriter, r *http.Request) {
	var req patchMeRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.Username == nil {
		writeError(w, http.StatusBadRequest, "send the field: username")
		return
	}
	username, msg := normalizeUsername(*req.Username)
	if msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	u, err := s.store.UpdateUsername(r.Context(), currentUser(r), username)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, u)
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

func (s *Server) changePassword(w http.ResponseWriter, r *http.Request) {
	var req changePasswordRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.CurrentPassword == "" {
		writeError(w, http.StatusBadRequest, "current_password is required")
		return
	}
	if msg := validatePassword(req.NewPassword); msg != "" {
		writeError(w, http.StatusBadRequest, "new_password: "+msg)
		return
	}
	id := currentUser(r)
	hash, err := s.store.GetPasswordHash(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if !auth.CheckPassword(hash, req.CurrentPassword) {
		writeError(w, http.StatusBadRequest, "current password is wrong")
		return
	}
	newHash, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if err := s.store.UpdatePassword(r.Context(), id, newHash); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type profileRequest struct {
	CodeforcesHandle string `json:"codeforces_handle"`
	TargetRating     *int   `json:"target_rating"`
	Bio              string `json:"bio"`
}

func (s *Server) putProfile(w http.ResponseWriter, r *http.Request) {
	var req profileRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	in := store.ProfileInput{
		CodeforcesHandle: strings.TrimSpace(req.CodeforcesHandle),
		TargetRating:     req.TargetRating,
		Bio:              strings.TrimSpace(req.Bio),
	}
	switch {
	case len(in.CodeforcesHandle) > 24:
		writeError(w, http.StatusBadRequest, "codeforces_handle must be at most 24 characters")
		return
	case len(in.Bio) > 500:
		writeError(w, http.StatusBadRequest, "bio must be at most 500 characters")
		return
	}
	if msg := validateRating(in.TargetRating); msg != "" {
		writeError(w, http.StatusBadRequest, "target_"+msg)
		return
	}
	u, err := s.store.UpdateProfile(r.Context(), currentUser(r), in)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, u)
}

func (s *Server) deleteMe(w http.ResponseWriter, r *http.Request) {
	if err := s.store.DeleteUser(r.Context(), currentUser(r)); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
