package telemetry

import (
	"context"
	"database/sql"
	"errors"
)

// Recordable reports whether an error is worth failing a span over.
func Recordable(err error) bool {
	switch {
	case err == nil:
		return false
	case errors.Is(err, sql.ErrNoRows):
		return false
	case errors.Is(err, context.Canceled):
		return false
	default:
		return true
	}
}
