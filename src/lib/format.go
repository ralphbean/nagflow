package lib

import (
	"fmt"
	"time"
)

// FormatHyperlink generates OSC 8 escape codes for clickable terminal links
// T037: Format: \x1b]8;;{URL}\x1b\\{text}\x1b]8;;\x1b\\
func FormatHyperlink(url, text string) string {
	return fmt.Sprintf("\x1b]8;;%s\x1b\\%s\x1b]8;;\x1b\\", url, text)
}

// FormatTimestamp combines absolute and relative time formatting
// T038: Format: "YYYY-MM-DD (X time ago)"
func FormatTimestamp(t time.Time) string {
	absolute := t.Format("2006-01-02")
	relative := HumanizeTime(time.Since(t))
	return fmt.Sprintf("%s (%s)", absolute, relative)
}

// HumanizeTime converts duration to human-readable format
// T039: Convert duration to "X minutes/hours/days ago"
func HumanizeTime(d time.Duration) string {
	if d < time.Minute {
		return "just now"
	} else if d < time.Hour {
		mins := int(d.Minutes())
		if mins == 1 {
			return "1 minute ago"
		}
		return fmt.Sprintf("%d minutes ago", mins)
	} else if d < 24*time.Hour {
		hours := int(d.Hours())
		if hours == 1 {
			return "1 hour ago"
		}
		return fmt.Sprintf("%d hours ago", hours)
	} else {
		days := int(d.Hours() / 24)
		if days == 1 {
			return "1 day ago"
		}
		return fmt.Sprintf("%d days ago", days)
	}
}

// TruncateString truncates string to maxLen with "..." if longer
// T040: Truncate with "..." if longer than maxLen
func TruncateString(s string, maxLen int) string {
	if maxLen <= 0 {
		return "..."
	}
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return "..."
	}
	return s[:maxLen-3] + "..."
}
