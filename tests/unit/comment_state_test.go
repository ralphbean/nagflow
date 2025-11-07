package unit

import (
	"testing"
	"time"

	"github.com/rbean/nagflow/src/models"
)

// T015 [P] [US1] Write unit test for IsUnprocessed()
func TestPRActivityState_IsUnprocessed(t *testing.T) {
	tests := []struct {
		name    string
		state   *models.PRActivityState
		comment models.Comment
		want    bool
	}{
		{
			name: "new comment after last seen - unprocessed",
			state: &models.PRActivityState{
				PRNumber:            123,
				Repository:          "owner/repo",
				LastSeenAt:          time.Date(2025, 11, 1, 10, 0, 0, 0, time.UTC),
				ProcessedCommentIDs: []string{},
			},
			comment: models.Comment{
				ID:        "IC_001",
				CreatedAt: time.Date(2025, 11, 2, 10, 0, 0, 0, time.UTC),
			},
			want: true,
		},
		{
			name: "old comment before last seen - processed",
			state: &models.PRActivityState{
				PRNumber:            123,
				Repository:          "owner/repo",
				LastSeenAt:          time.Date(2025, 11, 2, 10, 0, 0, 0, time.UTC),
				ProcessedCommentIDs: []string{},
			},
			comment: models.Comment{
				ID:        "IC_001",
				CreatedAt: time.Date(2025, 11, 1, 10, 0, 0, 0, time.UTC),
			},
			want: false,
		},
		{
			name: "comment in processed list - processed",
			state: &models.PRActivityState{
				PRNumber:            123,
				Repository:          "owner/repo",
				LastSeenAt:          time.Date(2025, 11, 1, 10, 0, 0, 0, time.UTC),
				ProcessedCommentIDs: []string{"IC_001", "IC_002"},
			},
			comment: models.Comment{
				ID:        "IC_001",
				CreatedAt: time.Date(2025, 11, 2, 10, 0, 0, 0, time.UTC),
			},
			want: false,
		},
		{
			name: "zero time (never seen) - all unprocessed",
			state: &models.PRActivityState{
				PRNumber:            123,
				Repository:          "owner/repo",
				LastSeenAt:          time.Time{},
				ProcessedCommentIDs: []string{},
			},
			comment: models.Comment{
				ID:        "IC_001",
				CreatedAt: time.Date(2025, 11, 1, 10, 0, 0, 0, time.UTC),
			},
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.state.IsUnprocessed(tt.comment)
			if got != tt.want {
				t.Errorf("IsUnprocessed() = %v, want %v", got, tt.want)
			}
		})
	}
}
