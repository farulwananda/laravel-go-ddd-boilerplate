package application

import (
	"context"
	"log/slog"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/modules/catalog"
	"app/modules/order"
	"app/modules/order/domain"
)

// MarkPaid marks the order paid and dispatches OrderPaid. It is idempotent: a paid order is left as it is. An
// expired order is still marked paid, since the customer has paid, but its stock was already released, so it is
// logged for staff to check.
func MarkPaid(ctx context.Context, orderID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		found, err := model.Query[domain.Order]().LockForUpdate().Find(ctx, orderID)
		if err != nil {
			return err
		}
		if found.Status == domain.Paid {
			return nil
		}
		if found.Status == domain.Expired {
			slog.WarnContext(ctx, "Order paid after it expired; its stock was already released.", "order", found.Number)
		}

		now := date.Now(ctx)
		if err := model.Update(ctx, &found, db.Values{"status": domain.Paid, "paid_at": now}); err != nil {
			return err
		}

		return event.Dispatch(ctx, order.OrderPaid{OrderID: found.ID})
	})
}

// ExpireOrders expires every pending order whose deadline (plus the grace period) has passed, puts its stock back,
// and dispatches OrderExpired for each. It returns how many orders it expired.
func ExpireOrders(ctx context.Context) (int, error) {
	cutoff := date.Now(ctx).Add(-SettingsFrom(ctx).ExpiryGrace)
	due := model.Query[domain.Order]().WhereEq("status", domain.Pending).WhereLe("expires_at", cutoff)

	expired := 0
	for orders, err := range due.ChunkByID(ctx, 100) {
		if err != nil {
			return expired, err
		}
		for _, candidate := range orders {
			done, err := expire(ctx, candidate.ID)
			if err != nil {
				return expired, err
			}
			if done {
				expired++
			}
		}
	}

	return expired, nil
}

// expire expires one order unless a payment got to it first.
func expire(ctx context.Context, orderID int64) (bool, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (bool, error) {
		found, err := model.Query[domain.Order]().With("items").LockForUpdate().Find(ctx, orderID)
		if err != nil || found.Status != domain.Pending {
			return false, err
		}
		if err := model.Update(ctx, &found, db.Values{"status": domain.Expired}); err != nil {
			return false, err
		}

		quantities := map[string]int{}
		for _, item := range found.Items {
			quantities[item.ProductPublicID] += item.Quantity
		}
		if err := catalog.ReleaseStock(ctx, quantities); err != nil {
			return false, err
		}

		return true, event.Dispatch(ctx, order.OrderExpired{OrderID: found.ID})
	})
}
