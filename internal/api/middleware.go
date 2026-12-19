package api

import (
	"context"
	"net/http"
	"strings"
	"time"

	"problemlog/internal/auth"
)

type ctxKey struct{}

type authContext struct {
	userID    int64
	tokenHash string
	expiresAt time.Time
}

func (s *Server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		raw = strings.TrimSpace(raw)
		if !ok || raw == "" {
			unauthorized(w, "missing token, send header Authorization: Bearer <token>")
			return
		}
		userID, exp, err := s.tokens.ParseWithExpiry(raw)
		if err != nil {
			unauthorized(w, err.Error())
			return
		}
		tokenHash := auth.HashToken(raw)
		revoked, err := s.store.IsTokenRevoked(r.Context(), tokenHash)
		if err != nil {
			writeStoreError(w, err)
			return
		}
		if revoked {
			unauthorized(w, "token was logged out, please log in again")
			return
		}
		// token can still be valid after DELETE /me, so check the user is still there
		exists, err := s.store.UserExists(r.Context(), userID)
		if err != nil {
			writeStoreError(w, err)
			return
		}
		if !exists {
			unauthorized(w, "user of this token no longer exists")
			return
		}
		ac := authContext{userID: userID, tokenHash: tokenHash, expiresAt: exp}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, ac)))
	})
}

func currentUser(r *http.Request) int64 {
	ac, _ := r.Context().Value(ctxKey{}).(authContext)
	return ac.userID
}

func currentAuth(r *http.Request) authContext {
	ac, _ := r.Context().Value(ctxKey{}).(authContext)
	return ac
}

func unauthorized(w http.ResponseWriter, msg string) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	writeError(w, http.StatusUnauthorized, msg)
}
