package merge

import "testing"

func TestStaleReviewVersionIsRejected(t *testing.T) {
	request := Request{ID: "m1", State: Reviewing, Version: 4}
	if err := request.Approve("reviewer", 3, true, "old", 100); err != ErrVersionConflict {
		t.Fatalf("expected stale review conflict, got %v", err)
	}
}
