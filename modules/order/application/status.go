package application

import (
	"context"
	"maps"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/modules/order"
	"app/modules/order/domain"
	"app/shared/messaging"
)

// ExpireOrders expires every pending order whose deadline (plus the grace period) has passed and records
// OrderExpired for each, which tells Catalog to put the stock back and Payment to expire the order's payments. It
// returns how many orders it expired.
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
		lines := make([]order.ExpiredLine, 0, len(quantities))
		for _, id := range slices.Sorted(maps.Keys(quantities)) {
			lines = append(lines, order.ExpiredLine{ProductID: id, Quantity: quantities[id]})
		}

		return true, messaging.Record(ctx, order.OrderExpired{OrderID: found.PublicID, Lines: lines})
	})
}
