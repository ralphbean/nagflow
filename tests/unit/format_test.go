package unit

import (
	"strings"
	"testing"
	"time"

	"github.com/rbean/nagflow/src/lib"
)

// T004: Test FormatHyperlink() function - OSC 8 escape code generation
func TestFormatHyperlink_BasicURL(t *testing.T) {
	// Setup
	url := "https://github.com/owner/repo/pull/123"
	text := "PR #123"

	// Execute
	result := lib.FormatHyperlink(url, text)

	// Assert - should contain OSC 8 escape codes
	if !strings.Contains(result, "\x1b]8;;") {
		t.Error("Expected result to contain OSC 8 opening escape code")
	}
	if !strings.Contains(result, url) {
		t.Errorf("Expected result to contain URL: %s", url)
	}
	if !strings.Contains(result, text) {
		t.Errorf("Expected result to contain visible text: %s", text)
	}
}

func TestFormatHyperlink_EmptyText(t *testing.T) {
	// Setup
	url := "https://example.com"
	text := ""

	// Execute
	result := lib.FormatHyperlink(url, text)

	// Assert - should still generate valid OSC 8 format
	if !strings.Contains(result, "\x1b]8;;") {
		t.Error("Expected result to contain OSC 8 escape code even with empty text")
	}
	if !strings.Contains(result, url) {
		t.Errorf("Expected result to contain URL: %s", url)
	}
}

func TestFormatHyperlink_EmptyURL(t *testing.T) {
	// Setup
	url := ""
	text := "Click here"

	// Execute
	result := lib.FormatHyperlink(url, text)

	// Assert - should still generate OSC 8 format structure
	if !strings.Contains(result, "\x1b]8;;") {
		t.Error("Expected result to contain OSC 8 escape code even with empty URL")
	}
	if !strings.Contains(result, text) {
		t.Errorf("Expected result to contain text: %s", text)
	}
}

func TestFormatHyperlink_SpecialCharacters(t *testing.T) {
	// Setup - URL with query parameters and fragments
	url := "https://github.com/owner/repo/pull/123?tab=files#diff-abc123"
	text := "View changes"

	// Execute
	result := lib.FormatHyperlink(url, text)

	// Assert - should preserve special characters
	if !strings.Contains(result, url) {
		t.Errorf("Expected result to preserve full URL with special chars: %s", url)
	}
}

// T005: Test FormatTimestamp() function - combined absolute/relative format
func TestFormatTimestamp_RecentTime(t *testing.T) {
	// Setup - 5 minutes ago
	timestamp := time.Now().Add(-5 * time.Minute)

	// Execute
	result := lib.FormatTimestamp(timestamp)

	// Assert - should contain both absolute date and relative time
	// Format: "YYYY-MM-DD (X minutes ago)"
	if !strings.Contains(result, "-") {
		t.Error("Expected result to contain date separator (YYYY-MM-DD format)")
	}
	if !strings.Contains(result, "(") || !strings.Contains(result, ")") {
		t.Error("Expected result to contain parentheses around relative time")
	}
	if !strings.Contains(result, "ago") {
		t.Error("Expected result to contain 'ago' for relative time")
	}
}

func TestFormatTimestamp_SpecificDate(t *testing.T) {
	// Setup - specific date: October 24, 2025
	timestamp := time.Date(2025, 10, 24, 14, 30, 0, 0, time.UTC)

	// Execute
	result := lib.FormatTimestamp(timestamp)

	// Assert - should contain the absolute date
	if !strings.Contains(result, "2025") {
		t.Errorf("Expected result to contain year '2025', got: %s", result)
	}
	if !strings.Contains(result, "10") {
		t.Errorf("Expected result to contain month '10', got: %s", result)
	}
	if !strings.Contains(result, "24") {
		t.Errorf("Expected result to contain day '24', got: %s", result)
	}
}

func TestFormatTimestamp_FutureTime(t *testing.T) {
	// Setup - future time (edge case)
	timestamp := time.Now().Add(5 * time.Hour)

	// Execute
	result := lib.FormatTimestamp(timestamp)

	// Assert - should still format without errors
	if result == "" {
		t.Error("Expected result to be non-empty even for future time")
	}
}

// T006: Test HumanizeTime() function - minute/hour/day formatting
func TestHumanizeTime_JustNow(t *testing.T) {
	// Setup - less than 1 minute
	duration := 30 * time.Second

	// Execute
	result := lib.HumanizeTime(duration)

	// Assert
	expected := "just now"
	if result != expected {
		t.Errorf("Expected '%s' for 30 seconds, got: %s", expected, result)
	}
}

func TestHumanizeTime_Minutes(t *testing.T) {
	// Setup - 15 minutes
	duration := 15 * time.Minute

	// Execute
	result := lib.HumanizeTime(duration)

	// Assert - should contain "minute" and "ago"
	if !strings.Contains(result, "minute") {
		t.Errorf("Expected result to contain 'minute' for 15 minutes, got: %s", result)
	}
	if !strings.Contains(result, "ago") {
		t.Errorf("Expected result to contain 'ago', got: %s", result)
	}
	if !strings.Contains(result, "15") {
		t.Errorf("Expected result to contain '15', got: %s", result)
	}
}

func TestHumanizeTime_OneMinute(t *testing.T) {
	// Setup - exactly 1 minute
	duration := 1 * time.Minute

	// Execute
	result := lib.HumanizeTime(duration)

	// Assert
	if !strings.Contains(result, "1") {
		t.Errorf("Expected result to contain '1', got: %s", result)
	}
	if !strings.Contains(result, "minute") {
		t.Errorf("Expected result to contain 'minute', got: %s", result)
	}
}

func TestHumanizeTime_Hours(t *testing.T) {
	// Setup - 3 hours
	duration := 3 * time.Hour

	// Execute
	result := lib.HumanizeTime(duration)

	// Assert - should contain "hour" and "ago"
	if !strings.Contains(result, "hour") {
		t.Errorf("Expected result to contain 'hour' for 3 hours, got: %s", result)
	}
	if !strings.Contains(result, "ago") {
		t.Errorf("Expected result to contain 'ago', got: %s", result)
	}
	if !strings.Contains(result, "3") {
		t.Errorf("Expected result to contain '3', got: %s", result)
	}
}

func TestHumanizeTime_OneHour(t *testing.T) {
	// Setup - exactly 1 hour
	duration := 1 * time.Hour

	// Execute
	result := lib.HumanizeTime(duration)

	// Assert
	if !strings.Contains(result, "1") {
		t.Errorf("Expected result to contain '1', got: %s", result)
	}
	if !strings.Contains(result, "hour") {
		t.Errorf("Expected result to contain 'hour', got: %s", result)
	}
}

func TestHumanizeTime_Days(t *testing.T) {
	// Setup - 5 days
	duration := 5 * 24 * time.Hour

	// Execute
	result := lib.HumanizeTime(duration)

	// Assert - should contain "day" and "ago"
	if !strings.Contains(result, "day") {
		t.Errorf("Expected result to contain 'day' for 5 days, got: %s", result)
	}
	if !strings.Contains(result, "ago") {
		t.Errorf("Expected result to contain 'ago', got: %s", result)
	}
	if !strings.Contains(result, "5") {
		t.Errorf("Expected result to contain '5', got: %s", result)
	}
}

func TestHumanizeTime_OneDay(t *testing.T) {
	// Setup - exactly 1 day
	duration := 24 * time.Hour

	// Execute
	result := lib.HumanizeTime(duration)

	// Assert
	if !strings.Contains(result, "1") {
		t.Errorf("Expected result to contain '1', got: %s", result)
	}
	if !strings.Contains(result, "day") {
		t.Errorf("Expected result to contain 'day', got: %s", result)
	}
}

// T007: Test TruncateString() function - 200 char truncation with "..."
func TestTruncateString_ShortString(t *testing.T) {
	// Setup - string shorter than max length
	input := "This is a short string"
	maxLen := 200

	// Execute
	result := lib.TruncateString(input, maxLen)

	// Assert - should return unchanged
	if result != input {
		t.Errorf("Expected short string to be unchanged, got: %s", result)
	}
}

func TestTruncateString_ExactLength(t *testing.T) {
	// Setup - string exactly at max length
	input := strings.Repeat("a", 200)
	maxLen := 200

	// Execute
	result := lib.TruncateString(input, maxLen)

	// Assert - should return unchanged (no "...")
	if result != input {
		t.Error("Expected string at exact max length to be unchanged")
	}
	if len(result) != 200 {
		t.Errorf("Expected result length to be 200, got: %d", len(result))
	}
}

func TestTruncateString_LongString(t *testing.T) {
	// Setup - string longer than max length
	input := strings.Repeat("a", 250) + "more text"
	maxLen := 200

	// Execute
	result := lib.TruncateString(input, maxLen)

	// Assert - should be truncated with "..."
	if !strings.HasSuffix(result, "...") {
		t.Error("Expected truncated string to end with '...'")
	}
	if len(result) > maxLen {
		t.Errorf("Expected result length ≤ %d, got: %d", maxLen, len(result))
	}
}

func TestTruncateString_TruncationPreservesContent(t *testing.T) {
	// Setup - string with identifiable prefix
	prefix := "This PR adds authentication to the API"
	input := prefix + strings.Repeat(" more details", 50)
	maxLen := 50

	// Execute
	result := lib.TruncateString(input, maxLen)

	// Assert - should preserve beginning of string
	if !strings.HasPrefix(result, "This PR adds") {
		t.Errorf("Expected result to preserve prefix, got: %s", result)
	}
	if !strings.HasSuffix(result, "...") {
		t.Error("Expected truncated string to end with '...'")
	}
}

func TestTruncateString_EmptyString(t *testing.T) {
	// Setup - empty string
	input := ""
	maxLen := 200

	// Execute
	result := lib.TruncateString(input, maxLen)

	// Assert - should return empty string
	if result != "" {
		t.Errorf("Expected empty string to remain empty, got: %s", result)
	}
}

func TestTruncateString_ZeroMaxLen(t *testing.T) {
	// Setup - max length 0 (edge case)
	input := "Some text"
	maxLen := 0

	// Execute
	result := lib.TruncateString(input, maxLen)

	// Assert - should handle gracefully (return "..." or empty)
	if len(result) > 3 {
		t.Errorf("Expected result to be at most 3 chars ('...'), got: %d chars", len(result))
	}
}
