package api

import (
	"reflect"
	"strings"
	"testing"
)

func TestNormalizeTags(t *testing.T) {
	got, msg := normalizeTags([]string{" DP ", "dp", "", "Binary Search"})
	if msg != "" {
		t.Fatalf("unexpected error %q", msg)
	}
	want := []string{"dp", "binary search"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}

	many := make([]string, 11)
	for i := range many {
		many[i] = strings.Repeat("a", i+1)
	}
	if _, msg := normalizeTags(many); msg == "" {
		t.Error("11 tags should be rejected")
	}
	if _, msg := normalizeTags([]string{strings.Repeat("x", 41)}); msg == "" {
		t.Error("41 char tag should be rejected")
	}
}

func TestNormalizeTagName(t *testing.T) {
	if name, msg := normalizeTagName("  Greedy "); msg != "" || name != "greedy" {
		t.Errorf("got %q %q", name, msg)
	}
	if _, msg := normalizeTagName("   "); msg == "" {
		t.Error("empty name should be rejected")
	}
}

func TestValidateRating(t *testing.T) {
	for _, c := range []struct {
		r  int
		ok bool
	}{{800, true}, {3500, true}, {799, false}, {3501, false}} {
		r := c.r
		if got := validateRating(&r) == ""; got != c.ok {
			t.Errorf("rating %d: ok=%v, want %v", c.r, got, c.ok)
		}
	}
	if validateRating(nil) != "" {
		t.Error("nil rating is allowed (optional)")
	}
}

func TestNormalizeUsername(t *testing.T) {
	if name, msg := normalizeUsername("  Demo_1 "); msg != "" || name != "demo_1" {
		t.Errorf("got %q %q", name, msg)
	}
	for _, bad := range []string{"ab", "has space", "dash-name", strings.Repeat("a", 31)} {
		if _, msg := normalizeUsername(bad); msg == "" {
			t.Errorf("%q should be rejected", bad)
		}
	}
}

func TestValidatePassword(t *testing.T) {
	if validatePassword("password123") != "" {
		t.Error("good password rejected")
	}
	if validatePassword("short") == "" {
		t.Error("7 chars should be rejected")
	}
	if validatePassword(strings.Repeat("x", 73)) == "" {
		t.Error("73 bytes should be rejected")
	}
}
