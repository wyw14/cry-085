package merge

import "testing"

func TestMergeRequestRequiresChecksAndReviews(t *testing.T) {
	r := Request{ID: "m1", State: Draft, Version: 1}
	if err := r.Submit(); err != nil {
		t.Fatal(err)
	}
	if err := r.StartReview(); err != nil {
		t.Fatal(err)
	}
	if err := r.Approve("reviewer", 2, true, "ok", 100); err != nil {
		t.Fatal(err)
	}
	if err := r.AddCheck("unit", true, "pass", 100); err != nil {
		t.Fatal(err)
	}
	if !r.ReadyToMerge() {
		t.Fatalf("request should be approved: %#v", r)
	}
	if err := r.Merge(); err != nil {
		t.Fatal(err)
	}
}
func TestOptimisticReviewRejectsStaleVersion(t *testing.T) {
	r := Request{State: Reviewing, Version: 3}
	if err := r.Approve("a", 2, true, "", 100); err != ErrVersionConflict {
		t.Fatalf("expected version conflict, got %v", err)
	}
}
