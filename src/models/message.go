package models

// ReminderMessage represents a generated reminder message for a reviewer
type ReminderMessage struct {
	Reviewer  string `json:"reviewer"`
	PRNumber  int    `json:"pr_number"`
	PRTitle   string `json:"pr_title"`
	Message   string `json:"message"`
	Generated bool   `json:"generated"` // true if AI-generated, false if template-based
}
