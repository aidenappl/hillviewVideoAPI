package query

import (
	"fmt"

	sq "github.com/Masterminds/squirrel"
	"github.com/hillview.tv/videoAPI/db"
)

// ConfirmNewsletterSignup subscribes a confirmed address (double opt-in): a new row, or an
// earlier unsubscribed one turned back on. Confirming twice is a no-op.
func ConfirmNewsletterSignup(db db.Queryable, email string) error {
	query, args, err := sq.Insert("newsletter").Columns("email").Values(email).
		Suffix("ON DUPLICATE KEY UPDATE subscribed = true").ToSql()
	if err != nil {
		return fmt.Errorf("failed to build query: %w", err)
	}
	if _, err := db.Exec(query, args...); err != nil {
		return fmt.Errorf("failed to subscribe: %w", err)
	}
	return nil
}
