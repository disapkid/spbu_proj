package model

import (
	"testing"
	"time"
)

func TestStatusCanTransitionTo(t *testing.T) {
	all := []Status{Submitted, OnWork, Approved, Rejected}
	allowed := map[[2]Status]bool{
		{Submitted, OnWork}:   true,
		{Submitted, Approved}: true,
		{Submitted, Rejected}: true,
		{OnWork, Approved}:    true,
		{OnWork, Rejected}:    true,
	}
	for _, from := range all {
		if !from.Valid() {
			t.Fatalf("expected status %q to be valid", from)
		}
		for _, to := range all {
			want := allowed[[2]Status{from, to}]
			if got := from.CanTransitionTo(to); got != want {
				t.Fatalf("%s -> %s: got %v, want %v", from, to, got, want)
			}
		}
	}
	if Status("unknown").Valid() || Submitted.CanTransitionTo("unknown") || Status("unknown").CanTransitionTo(OnWork) {
		t.Fatal("unknown status must not be valid or transitionable")
	}
}

func TestApplicationStoryForRejected(t *testing.T) {
	app := Application{
		Status: Rejected,
		Date:   time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC),
	}
	story := app.Story()
	if len(story) != 3 || !story[0].Done || !story[1].Done || !story[2].Done || story[2].Label != "Отклонено" {
		t.Fatalf("unexpected story for rejected application: %+v", story)
	}
}

func TestProfileIsAdmin(t *testing.T) {
	if !(Profile{Role: "admin"}).IsAdmin() {
		t.Fatal("expected role 'admin' to be admin")
	}
	for _, role := range []string{"", "Доцент", "Admin", "admin "} {
		if (Profile{Role: role}).IsAdmin() {
			t.Fatalf("did not expect role %q to be admin", role)
		}
	}
}
