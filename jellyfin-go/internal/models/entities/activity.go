package entities

import (
	"time"

	"github.com/google/uuid"
)

// ActivityLogEntry represents an entry in the activity log.
type ActivityLogEntry struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	Name      string    `json:"Name"`
	Overview  string    `json:"Overview,omitempty"`
	Type      string    `json:"Type"`
	UserID    *uuid.UUID `json:"UserId,omitempty" gorm:"type:uuid"`
	ItemID    *uuid.UUID `json:"ItemId,omitempty" gorm:"type:uuid"`
	Date      time.Time `json:"Date" gorm:"autoCreateTime;index"`
	Severity  string    `json:"Severity"`
}

// ScheduledTask represents a scheduled task definition.
type ScheduledTask struct {
	ID          string    `json:"Id" gorm:"primaryKey"`
	Name        string    `json:"Name"`
	Description string    `json:"Description,omitempty"`
	Category    string    `json:"Category,omitempty"`
	State       string    `json:"State"`
	CurrentProgress *float64 `json:"CurrentProgress,omitempty"`
	LastExecutionResult *TaskResult `json:"LastExecutionResult,omitempty" gorm:"embedded;embeddedPrefix:last_"`
}

// TaskResult holds the result of a task execution.
type TaskResult struct {
	StartTimeUtc time.Time `json:"StartTimeUtc"`
	EndTimeUtc   time.Time `json:"EndTimeUtc"`
	Status       string    `json:"Status"`
	Name         string    `json:"Name"`
	Key          string    `json:"Key"`
	ErrorMessage string    `json:"ErrorMessage,omitempty"`
}
