package application

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/modules/auth"
	"app/modules/order"
	"app/modules/payment/domain"
)

// CreatePayment creates a VA or QRIS payment for the customer's order. An unexpired pending payment with the same
// method and bank is returned instead of creating a second one. It fails with *order.NotPayable or
// *domain.GatewayError; a payment the gateway refused is kept as failed.
func CreatePayment(ctx context.Context, orderPublicID string, customerID int64, method domain.Method, bank *domain.Bank) (domain.Payment, error) {
	payable, err := order.PayableOrderFor(ctx, orderPublicID, customerID)
	if err != nil {
		return domain.Payment{}, err
	}

	now := date.Now(ctx)
	existing, err := model.Query[domain.Payment]().
		WhereEq("order_id", payable.ID).
		WhereEq("method", method).
		When(bank != nil, func(q *model.Builder[domain.Payment]) *model.Builder[domain.Payment] {
			return q.WhereEq("bank", *bank)
		}).
		When(bank == nil, func(q *model.Builder[domain.Payment]) *model.Builder[domain.Payment] {
			return q.WhereNull("bank")
		}).
		WhereEq("status", domain.Pending).
		OrderByDesc("id").
		First(ctx)
	if err == nil && existing.AwaitingPayment(now) {
		return existing, nil
	}
	if _, missing := errors.AsType[*db.NotFoundError](err); err != nil && !missing {
		return domain.Payment{}, err
	}

	customer, err := auth.FindCustomer(ctx, customerID)
	if err != nil {
		return domain.Payment{}, err
	}
	var customerNumber *string
	if method == domain.VirtualAccount {
		number, err := newCustomerNumber(ctx)
		if err != nil {
			return domain.Payment{}, err
		}
		customerNumber = &number
	}

	payment := domain.Payment{
		OrderID: payable.ID, OrderPublicID: payable.PublicID, UserID: customer.ID, UserPublicID: customer.PublicID,
		Reference: payable.Number + "-" + strings.ToUpper(str.Random(4)), Method: method, Bank: bank,
		Amount: payable.Amount, Status: domain.Pending, VirtualAccountCustomerNumber: customerNumber,
	}
	if err := model.Create(ctx, &payment); err != nil {
		return domain.Payment{}, err
	}

	settings := SettingsFrom(ctx)
	expiresAt := now.Add(settings.Expiry)
	if payable.ExpiresAt.Before(expiresAt) {
		expiresAt = payable.ExpiresAt
	}

	var instruction domain.Instruction
	switch method {
	case domain.VirtualAccount:
		instruction, err = settings.Gateway.CreateVirtualAccount(ctx, domain.VirtualAccountRequest{
			Reference: payment.Reference, Amount: payment.Amount, Bank: *bank, CustomerNumber: *customerNumber,
			CustomerName: customer.Name, CustomerEmail: customer.Email, ExpiresAt: expiresAt,
		})
	case domain.Qris:
		instruction, err = settings.Gateway.CreateQris(ctx, domain.QrisRequest{
			Reference: payment.Reference, Amount: payment.Amount, ExpiresAt: expiresAt,
		})
	}
	if err != nil {
		if failErr := model.Update(ctx, &payment, db.Values{"status": domain.Failed}); failErr != nil {
			return domain.Payment{}, errors.Join(err, failErr)
		}

		return domain.Payment{}, err
	}

	expires := instruction.ExpiresAt
	err = model.Update(ctx, &payment, db.Values{
		"virtual_account_number": instruction.VirtualAccountNumber,
		"qr_content":             instruction.QrContent,
		"expires_at":             &expires,
		"gateway_payload":        db.NewJSON(instruction.Payload),
	})

	return payment, err
}

// newCustomerNumber is a DOKU customerNo: 10 digits, since a ULID won't do. Random rather than the payment id, which
// would let a customer guess how many payments exist; the unique index stops the (1 in 10^10) collision a race could
// miss.
func newCustomerNumber(ctx context.Context) (string, error) {
	for {
		number := fmt.Sprintf("%010d", rand.Int64N(10_000_000_000))
		taken, err := model.Query[domain.Payment]().WhereEq("virtual_account_customer_number", number).Exists(ctx)
		if err != nil || !taken {
			return number, err
		}
	}
}
