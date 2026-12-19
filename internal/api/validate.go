package api

import (
	"regexp"
	"strings"
)

const (
	maxTags       = 10
	maxTagNameLen = 40
	minPassword   = 8
	maxPassword   = 72 // bcrypt only uses the first 72 bytes
)

var usernameRe = regexp.MustCompile(`^[a-z0-9_]{3,30}$`)

func validStatus(s string) bool { return s == "todo" || s == "attempted" || s == "solved" }

func validateRating(r *int) string {
	if r != nil && (*r < 800 || *r > 3500) {
		return "rating must be between 800 and 3500"
	}
	return ""
}

func normalizeTagName(s string) (string, string) {
	name := strings.ToLower(strings.TrimSpace(s))
	switch {
	case name == "":
		return "", "name is required"
	case len(name) > maxTagNameLen:
		return "", "tag name must be at most 40 characters"
	}
	return name, ""
}

func normalizeTags(in []string) ([]string, string) {
	out := make([]string, 0, len(in))
	seen := make(map[string]bool, len(in))
	for _, t := range in {
		t = strings.ToLower(strings.TrimSpace(t))
		if t == "" || seen[t] {
			continue
		}
		if len(t) > maxTagNameLen {
			return nil, "each tag must be at most 40 characters"
		}
		seen[t] = true
		out = append(out, t)
	}
	if len(out) > maxTags {
		return nil, "at most 10 tags are allowed"
	}
	return out, ""
}

func normalizeUsername(s string) (string, string) {
	name := strings.ToLower(strings.TrimSpace(s))
	if !usernameRe.MatchString(name) {
		return "", "username must be 3-30 characters: letters, digits or _"
	}
	return name, ""
}

func validatePassword(p string) string {
	switch {
	case len(p) < minPassword:
		return "password must be at least 8 characters"
	case len(p) > maxPassword:
		return "password must be at most 72 bytes"
	}
	return ""
}
