// Package application holds the Catalog module's use cases: the activity log of staff changes.
package application

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/model"

	"app/modules/catalog/domain"
	"app/shared/activity"
)

// Listeners keep staff changes to the catalog in the activity log: who changed which fields, from what to what.
// They run at dispatch, inside the write's transaction and with the signed-in staff member as the causer.
var Listeners = []laravel.Listener{
	laravel.ListenAtDispatch(logCreated[domain.Category]),
	laravel.ListenAtDispatch(logUpdated[domain.Category]),
	laravel.ListenAtDispatch(logDeleted[domain.Category]),
	laravel.ListenAtDispatch(logCreated[domain.Product]),
	laravel.ListenAtDispatch(logUpdated[domain.Product]),
	laravel.ListenAtDispatch(logDeleted[domain.Product]),
}

type logged interface {
	LogAttributes() map[string]any
	LogSubject() (string, int64)
}

func logCreated[M logged](ctx context.Context, e model.Created[M]) error {
	return record(ctx, e.Model, "created", map[string]any{"attributes": e.Model.LogAttributes()})
}

// logUpdated records only the fields that changed, and nothing when only the timestamps did.
func logUpdated[M logged](ctx context.Context, e model.Updated[M]) error {
	old, changed := map[string]any{}, map[string]any{}
	for _, change := range e.Changes {
		if change.Column == "updated_at" || change.Column == "created_at" {
			continue
		}
		old[change.Column], changed[change.Column] = change.Old, change.New
	}
	if len(changed) == 0 {
		return nil
	}

	return record(ctx, e.Model, "updated", map[string]any{"old": old, "attributes": changed})
}

func logDeleted[M logged](ctx context.Context, e model.Deleted[M]) error {
	return record(ctx, e.Model, "deleted", map[string]any{"old": e.Model.LogAttributes()})
}

func record(ctx context.Context, subject logged, event string, properties map[string]any) error {
	subjectType, subjectID := subject.LogSubject()

	return activity.Record(ctx, activity.Entry{
		Log: "catalog", Event: event, SubjectType: subjectType, SubjectID: subjectID, Properties: properties,
	})
}
