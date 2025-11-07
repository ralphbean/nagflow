package contract

import (
	"os"
	"testing"

	"github.com/rbean/nagflow/src/lib/comment"
)

// T043 [P] Write contract tests - verify API matches contract
func TestTrackerContract_NewTracker(t *testing.T) {
	// Create temp directory for state
	tmpDir := t.TempDir()

	// Test: NewTracker should create a tracker instance
	tracker, err := comment.NewTracker(tmpDir)
	if err != nil {
		t.Fatalf("NewTracker() failed: %v", err)
	}

	if tracker == nil {
		t.Error("NewTracker() returned nil tracker")
	}
}

func TestTrackerContract_NewTrackerWithEmptyDir(t *testing.T) {
	// Test: NewTracker with empty string should use default location
	tracker, err := comment.NewTracker("")
	if err != nil {
		t.Fatalf("NewTracker(\"\") failed: %v", err)
	}

	if tracker == nil {
		t.Error("NewTracker(\"\") returned nil tracker")
	}

	// Verify default directory exists
	homeDir, _ := os.UserHomeDir()
	expectedDir := homeDir + "/.config/nagflow/comment-state"
	if _, err := os.Stat(expectedDir); os.IsNotExist(err) {
		t.Errorf("Default directory not created: %s", expectedDir)
	}
}

func TestTrackerContract_GetActivityState(t *testing.T) {
	tmpDir := t.TempDir()
	tracker, err := comment.NewTracker(tmpDir)
	if err != nil {
		t.Fatalf("Setup failed: %v", err)
	}

	// Test: GetActivityState for never-tracked PR should return empty state (not error)
	state, err := tracker.GetActivityState("owner/repo", 123)
	if err != nil {
		t.Errorf("GetActivityState() failed: %v", err)
	}

	if state == nil {
		t.Error("GetActivityState() returned nil state")
	}

	// Verify empty state properties
	if state.PRNumber != 123 {
		t.Errorf("PRNumber = %d, want 123", state.PRNumber)
	}

	if state.Repository != "owner/repo" {
		t.Errorf("Repository = %s, want owner/repo", state.Repository)
	}

	if len(state.ProcessedCommentIDs) != 0 {
		t.Errorf("ProcessedCommentIDs not empty for new state")
	}
}

func TestTrackerContract_MarkProcessedIdempotent(t *testing.T) {
	tmpDir := t.TempDir()
	tracker, err := comment.NewTracker(tmpDir)
	if err != nil {
		t.Fatalf("Setup failed: %v", err)
	}

	// Test: MarkProcessed should be idempotent
	commentID := "IC_test123"

	// Mark first time
	err = tracker.MarkProcessed("owner/repo", 123, commentID)
	if err != nil {
		t.Errorf("MarkProcessed() first call failed: %v", err)
	}

	// Mark second time (should not error)
	err = tracker.MarkProcessed("owner/repo", 123, commentID)
	if err != nil {
		t.Errorf("MarkProcessed() second call failed (not idempotent): %v", err)
	}

	// Verify only one entry
	state, _ := tracker.GetActivityState("owner/repo", 123)
	if len(state.ProcessedCommentIDs) != 1 {
		t.Errorf("ProcessedCommentIDs count = %d, want 1 (idempotent failed)", len(state.ProcessedCommentIDs))
	}
}

func TestTrackerContract_UpdateLastSeen(t *testing.T) {
	tmpDir := t.TempDir()
	tracker, err := comment.NewTracker(tmpDir)
	if err != nil {
		t.Fatalf("Setup failed: %v", err)
	}

	// Get initial state
	state1, _ := tracker.GetActivityState("owner/repo", 123)
	initialTime := state1.LastSeenAt

	// Update last seen
	err = tracker.UpdateLastSeen("owner/repo", 123)
	if err != nil {
		t.Errorf("UpdateLastSeen() failed: %v", err)
	}

	// Verify timestamp updated
	state2, _ := tracker.GetActivityState("owner/repo", 123)
	if !state2.LastSeenAt.After(initialTime) {
		t.Error("LastSeenAt not updated")
	}

	// Verify processed list unchanged
	if len(state2.ProcessedCommentIDs) != len(state1.ProcessedCommentIDs) {
		t.Error("UpdateLastSeen modified ProcessedCommentIDs")
	}
}
