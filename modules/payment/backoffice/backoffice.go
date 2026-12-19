// Package backoffice is the Payment module's backoffice channel: staff read every payment.
package backoffice

import (
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/modules/auth"
	"app/modules/payment"
	"app/modules/payment/domain"
	"app/shared/api"
)

func Routes(route *routing.Router) {
	viewers := route.Middleware(auth.RequirePermission{Permission: payment.PermissionView})
	viewers.Get("/payments", listPayments).Name("payments.index")
	viewers.Get("/payments/{payment}", showPayment).Name("payments.show")
}

type paymentResource struct {
	ID                   string         `json:"id"`
	OrderID              string         `json:"order_id"`
	UserID               string         `json:"user_id"`
	Reference            string         `json:"reference"`
	Method               domain.Method  `json:"method"`
	Bank                 *domain.Bank   `json:"bank"`
	Amount               int64          `json:"amount"`
	Status               domain.Status  `json:"status"`
	VirtualAccountNumber *string        `json:"virtual_account_number"`
	ExpiresAt            *string        `json:"expires_at"`
	PaidAt               *string        `json:"paid_at"`
	GatewayPayload       domain.Payload `json:"gateway_payload,omitzero"`
	CreatedAt            string         `json:"created_at"`
}

func newPaymentResource(p domain.Payment) paymentResource {
	return paymentResource{
		ID: p.PublicID, OrderID: p.OrderPublicID, UserID: p.UserPublicID, Reference: p.Reference, Method: p.Method,
		Bank: p.Bank, Amount: p.Amount, Status: p.Status, VirtualAccountNumber: p.VirtualAccountNumber,
		ExpiresAt: api.OptionalTime(p.ExpiresAt), PaidAt: api.OptionalTime(p.PaidAt), CreatedAt: api.Time(p.CreatedAt),
	}
}

type paymentFilters struct {
	Status  domain.Status `json:"status"`
	Method  domain.Method `json:"method"`
	OrderID string        `json:"order_id"`
	// Search matches the reference.
	Search string `json:"search"`
}

func listPayments(r *web.Request) *web.Response {
	filters, err := r.Query[paymentFilters]()
	if err != nil {
		return web.Fail(err)
	}

	payments := model.Query[domain.Payment]().
		When(filters.Status.IsValid(), func(q *model.Builder[domain.Payment]) *model.Builder[domain.Payment] {
			return q.WhereEq("status", filters.Status)
		}).
		When(filters.Method.IsValid(), func(q *model.Builder[domain.Payment]) *model.Builder[domain.Payment] {
			return q.WhereEq("method", filters.Method)
		}).
		When(filters.OrderID != "", func(q *model.Builder[domain.Payment]) *model.Builder[domain.Payment] {
			return q.WhereEq("order_public_id", filters.OrderID)
		}).
		When(filters.Search != "", func(q *model.Builder[domain.Payment]) *model.Builder[domain.Payment] {
			return q.WhereContains("reference", filters.Search)
		}).
		OrderByDesc("id")

	return api.Paginated(r, payments, api.Each(newPaymentResource))
}

// showPayment includes the raw gateway response, for support.
func showPayment(r *web.Request) *web.Response {
	found, err := model.FromRoute[domain.Payment](r)
	if err != nil {
		return web.Fail(err)
	}
	resource := newPaymentResource(found)
	resource.GatewayPayload = found.Payload()

	return api.OK(r, resource)
}
