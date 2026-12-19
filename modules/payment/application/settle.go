package application

import (
	"context"
	"errors"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/modules/order"
	"app/modules/payment"
	"app/modules/payment/domain"
)

// Settle marks the payment with reference paid when the paid amount matches, from a gateway notification or a
// status check, and dispatches PaymentSucceeded. It is idempotent: a paid payment is returned as it is and no event
// is sent again. A payment marked expired is still settled, since the gateway took the money. It returns false when
// no payment has the reference or the amount does not match.
func Settle(ctx context.Context, reference string, paidAmount int64) (domain.Payment, bool, error) {
	type result struct {
		payment domain.Payment
		found   bool
	}

	settled, err := db.TransactionValue(ctx, func(ctx context.Context) (result, error) {
		found, err := model.Query[domain.Payment]().WhereEq("reference", reference).LockForUpdate().First(ctx)
		if _, missing := errors.AsType[*db.NotFoundError](err); missing {
			return result{}, nil
		}
		if err != nil {
			return result{}, err
		}
		if found.Amount != paidAmount {
			return result{}, nil
		}
		if found.Status == domain.Paid {
			return result{found, true}, nil
		}

		now := date.Now(ctx)
		if err := model.Update(ctx, &found, db.Values{"status": domain.Paid, "paid_at": &now}); err != nil {
			return result{}, err
		}

		return result{found, true}, event.Dispatch(ctx, payment.PaymentSucceeded{OrderID: found.OrderID})
	})

	return settled.payment, settled.found, err
}

// CheckPending is the fallback for lost notifications: it asks the gateway about each pending or expired payment at
// least a minute old (DOKU's advice) until an hour past its expiry, so a payment made just before the deadline whose
// notification was lost is still settled. Paid ones are settled; unpaid pending ones past expiry are marked expired.
// A gateway failure is reported and the check moves on to the next payment.
func CheckPending(ctx context.Context) (paid, expired int, err error) {
	now := date.Now(ctx)
	gateway := SettingsFrom(ctx).Gateway
	due := model.Query[domain.Payment]().
		WhereIn("status", []domain.Status{domain.Pending, domain.Expired}).
		WhereNotNull("gateway_payload").
		WhereLe("created_at", now.Add(-time.Minute)).
		WhereGroup(func(q *model.Builder[domain.Payment]) *model.Builder[domain.Payment] {
			return q.WhereNull("expires_at").OrWhereGroup(func(q *model.Builder[domain.Payment]) *model.Builder[domain.Payment] {
				return q.WhereGe("expires_at", now.Add(-time.Hour))
			})
		})

	for payments, err := range due.ChunkByID(ctx, 100) {
		if err != nil {
			return paid, expired, err
		}
		for _, candidate := range payments {
			hasBeenPaid, err := gateway.HasBeenPaid(ctx, candidate)
			if _, refused := errors.AsType[*domain.GatewayError](err); refused {
				laravel.Report(ctx, err)
				continue
			}
			if err != nil {
				return paid, expired, err
			}

			switch {
			case hasBeenPaid:
				if _, _, err := Settle(ctx, candidate.Reference, candidate.Amount); err != nil {
					return paid, expired, err
				}
				paid++
			case candidate.Status == domain.Pending && candidate.ExpiresAt != nil && candidate.ExpiresAt.Before(now):
				if err := model.Update(ctx, &candidate, db.Values{"status": domain.Expired}); err != nil {
					return paid, expired, err
				}
				expired++
			}
		}
	}

	return paid, expired, nil
}

// Listeners expire an order's pending payments when the order expires.
var Listeners = []laravel.Listener{
	laravel.Listen(expirePayments),
}

func expirePayments(ctx context.Context, e order.OrderExpired) error {
	_, err := model.Query[domain.Payment]().
		WhereEq("order_id", e.OrderID).
		WhereEq("status", domain.Pending).
		Update(ctx, db.Values{"status": domain.Expired})

	return err
}
