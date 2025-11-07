package models

import "time"

// NudgeRecord tracks nudge history for cooldown enforcement
type NudgeRecord struct {
	PRNumber      int       `yaml:"prNumber"`
	Repository    string    `yaml:"repository"`
	ReviewerLogin string    `yaml:"reviewerLogin"` // For Feature 004
	AuthorLogin   string    `yaml:"authorLogin"`   // For Feature 007
	LastNudgedAt  time.Time `yaml:"lastNudgedAt"`
	CooldownUntil time.Time `yaml:"cooldownUntil"`
}

// CooldownList tracks all nudges for a PR
type CooldownList struct {
	PRNumber int           `yaml:"prNumber"`
	Repository string      `yaml:"repository"`
	Nudges   []NudgeRecord `yaml:"nudges"`
}
