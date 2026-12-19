// Package backoffice is the Payment module's backoffice channel: staff read every payment.
package backoffice

import (
	"strings"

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

// listPayments filters by `status`, `method`, `order_id` and `search` (reference).
func listPayments(r *web.Request) *web.Response {
	query := r.URL.Query()
	status := domain.Status(query.Get("status"))
	method := domain.Method(query.Get("method"))
	orderID := query.Get("order_id")
	search := strings.TrimSpace(query.Get("search"))

	payments := model.Query[domain.Payment]().
		When(status.IsValid(), func(q *model.Builder[domain.Payment]) *model.Builder[domain.Payment] {
			return q.WhereEq("status", status)
		}).
		When(method.IsValid(), func(q *model.Builder[domain.Payment]) *model.Builder[domain.Payment] {
			return q.WhereEq("method", method)
		}).
		When(orderID != "", func(q *model.Builder[domain.Payment]) *model.Builder[domain.Payment] {
			return q.WhereEq("order_public_id", orderID)
		}).
		When(search != "", func(q *model.Builder[domain.Payment]) *model.Builder[domain.Payment] {
			return q.WhereContains("reference", search)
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
