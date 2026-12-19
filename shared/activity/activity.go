// Package activity records who changed what (the activity log): catalog changes and role changes. The causer is
// the signed-in user of the context, if any.
package activity

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
)

// Entry is one change to record.
type Entry struct {
	// Log groups entries, such as "catalog" or "auth".
	Log string
	// Event is what happened to the subject: "created", "updated" or "deleted".
	Event string
	// Description names the change, such as "roles.updated"; it defaults to Event.
	Description string
	// SubjectType and SubjectID name the changed record, such as "product" and its id.
	SubjectType string
	SubjectID   int64
	// Properties hold the change itself, usually {"old": ..., "attributes": ...}.
	Properties map[string]any
}

// Record writes entry to the activity log.
func Record(ctx context.Context, entry Entry) error {
	description := entry.Description
	if description == "" {
		description = entry.Event
	}

	var causer *int64
	if id, err := strconv.ParseInt(auth.ID(ctx), 10, 64); err == nil {
		causer = &id
	}

	err := db.Table("activity_log").Insert(ctx, db.Values{
		"log_name":     entry.Log,
		"event":        entry.Event,
		"description":  description,
		"subject_type": entry.SubjectType,
		"subject_id":   entry.SubjectID,
		"causer_id":    causer,
		"properties":   db.NewJSON(entry.Properties),
		"created_at":   date.Now(ctx).UTC(),
	})
	if err != nil {
		return fmt.Errorf("recording %s activity on %s %d: %w", entry.Event, entry.SubjectType, entry.SubjectID, err)
	}

	return nil
}

// Prune deletes entries older than keep.
func Prune(ctx context.Context, keep time.Duration) (int64, error) {
	return db.Table("activity_log").WhereLt("created_at", date.Now(ctx).Add(-keep)).Delete(ctx)
}
