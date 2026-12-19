// Package client is the Payment module's client channel: a customer pays an order and follows the payment.
package client

import (
	"errors"
	"log/slog"
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/modules/auth"
	"app/modules/order"
	"app/modules/payment/application"
	"app/modules/payment/domain"
	"app/shared/api"
	"app/shared/rules"
)

func Routes(route *routing.Router) {
	customers := route.Middleware(auth.AccessToken)
	customers.Post("/orders/{order}/payments", createPayment).Middleware(api.Idempotency{}).Name("payments.store")
	customers.Get("/payments/{payment}", showPayment).Name("payments.show")
}

type paymentResource struct {
	ID                   string        `json:"id"`
	OrderID              string        `json:"order_id"`
	Reference            string        `json:"reference"`
	Method               domain.Method `json:"method"`
	Bank                 *domain.Bank  `json:"bank"`
	Amount               int64         `json:"amount"`
	Status               domain.Status `json:"status"`
	VirtualAccountNumber *string       `json:"virtual_account_number"`
	QrContent            *string       `json:"qr_content"`
	ExpiresAt            *string       `json:"expires_at"`
	PaidAt               *string       `json:"paid_at"`
}

func newPaymentResource(p domain.Payment) paymentResource {
	return paymentResource{
		ID: p.PublicID, OrderID: p.OrderPublicID, Reference: p.Reference, Method: p.Method, Bank: p.Bank,
		Amount: p.Amount, Status: p.Status, VirtualAccountNumber: p.VirtualAccountNumber, QrContent: p.QrContent,
		ExpiresAt: api.OptionalTime(p.ExpiresAt), PaidAt: api.OptionalTime(p.PaidAt),
	}
}

type createPaymentForm struct {
	Method domain.Method `json:"method"`
	Bank   *domain.Bank  `json:"bank"`
}

func (f *createPaymentForm) Rules() validation.Rules {
	return validation.For(f,
		rules.Field(&f.Method, "metode pembayaran", rules.Required, rules.In(domain.Methods...)),
		rules.Field(&f.Bank, "bank",
			rule.When(f.Method == domain.VirtualAccount, rules.Required),
			rule.When(f.Method == domain.Qris, rules.Prohibited),
			rules.In(domain.Banks...),
		),
	)
}

func createPayment(r *web.Request) *web.Response {
	form, err := r.Validate[createPaymentForm]()
	if err != nil {
		return web.Fail(err)
	}

	payment, err := application.CreatePayment(r, r.PathValue("order"), auth.UserID(r), form.Method, form.Bank)
	if notPayable, ok := errors.AsType[*order.NotPayable](err); ok {
		return web.Invalid("order", notPayable.Message)
	}
	if gatewayErr, ok := errors.AsType[*domain.GatewayError](err); ok {
		slog.ErrorContext(r, "The payment gateway refused a payment.", "error", gatewayErr)

		return web.Fail(&api.Error{Status: http.StatusBadGateway, Message: "Layanan pembayaran sedang gangguan. Coba lagi beberapa saat lagi."})
	}
	if err != nil {
		return web.Fail(err)
	}

	return api.Created(r, "Pembayaran berhasil dibuat.", newPaymentResource(payment))
}

// showPayment answers only the payment's customer.
func showPayment(r *web.Request) *web.Response {
	payment, err := model.FromRoute[domain.Payment](r)
	if err != nil {
		return web.Fail(err)
	}
	if payment.UserID != auth.UserID(r) {
		return web.Fail(&api.Error{Status: http.StatusForbidden, Message: api.GenericMessage(http.StatusForbidden)})
	}

	return api.OK(r, newPaymentResource(payment))
}
