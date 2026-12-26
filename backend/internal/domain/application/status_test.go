package application

import "testing"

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
