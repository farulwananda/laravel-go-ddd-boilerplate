// Package client is the Order module's client channel: a customer places and reads their own orders.
package client

import (
	"errors"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/modules/auth"
	"app/modules/catalog"
	"app/modules/order/application"
	"app/modules/order/domain"
	"app/shared/api"
	"app/shared/publicid"
	"app/shared/rules"
)

func Routes(route *routing.Router) {
	customers := route.Middleware(auth.AccessToken)
	customers.Get("/orders", listOrders).Name("orders.index")
	customers.Get("/orders/{order}", showOrder).Name("orders.show")
	customers.Post("/orders", placeOrder).Middleware(api.Idempotency{}).Name("orders.store")
}

type itemResource struct {
	ProductID   string `json:"product_id"`
	ProductName string `json:"product_name"`
	UnitPrice   int64  `json:"unit_price"`
	Quantity    int    `json:"quantity"`
	Subtotal    int64  `json:"subtotal"`
}

func newItemResource(item domain.OrderItem) itemResource {
	return itemResource{
		ProductID: item.ProductPublicID, ProductName: item.ProductName, UnitPrice: item.UnitPrice,
		Quantity: item.Quantity, Subtotal: item.Subtotal,
	}
}

type orderResource struct {
	ID          string         `json:"id"`
	Number      string         `json:"number"`
	Status      domain.Status  `json:"status"`
	TotalAmount int64          `json:"total_amount"`
	PaidAt      *string        `json:"paid_at"`
	Items       []itemResource `json:"items,omitzero"`
	ExpiresAt   string         `json:"expires_at"`
	CreatedAt   string         `json:"created_at"`
}

func newOrderResource(r *web.Request) func(domain.Order) orderResource {
	now := date.Now(r)

	return func(o domain.Order) orderResource {
		resource := orderResource{
			ID: o.PublicID, Number: o.Number, Status: o.CurrentStatus(now), TotalAmount: o.TotalAmount,
			PaidAt: api.OptionalTime(o.PaidAt), ExpiresAt: api.Time(o.ExpiresAt), CreatedAt: api.Time(o.CreatedAt),
		}
		if o.Items != nil {
			resource.Items = api.Map(o.Items, newItemResource)
		}

		return resource
	}
}

func listOrders(r *web.Request) *web.Response {
	orders := model.Query[domain.Order]().WhereEq("user_id", auth.UserID(r)).OrderByDesc("id")

	return api.Paginated(r, orders, api.Each(newOrderResource(r)))
}

// showOrder answers only the order's owner.
func showOrder(r *web.Request) *web.Response {
	found, err := model.Query[domain.Order]().With("items").WhereEq("public_id", r.PathValue("order")).First(r)
	if err != nil {
		return web.Fail(err)
	}
	if found.UserID != auth.UserID(r) {
		return web.Fail(&api.Error{Status: http.StatusForbidden, Message: api.GenericMessage(http.StatusForbidden)})
	}

	return api.OK(r, newOrderResource(r)(found))
}

type placeOrderForm struct {
	Items []orderLine `json:"items"`
}

type orderLine struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}

func (f *placeOrderForm) Rules() validation.Rules {
	return validation.For(f, rules.Field(&f.Items, "item pesanan", rules.Required, rules.MinItems(1), rules.MaxItems(50)))
}

func (l *orderLine) Rules() validation.Rules {
	return validation.For(l,
		rules.Field(&l.ProductID, "produk", rules.Required, rules.PublicID),
		rules.Field(&l.Quantity, "jumlah", rules.Required, rules.Min(1), rules.Max(1000)),
	)
}

func placeOrder(r *web.Request) *web.Response {
	form, err := r.Validate[placeOrderForm]()
	if err != nil {
		return web.Fail(err)
	}

	lines := make([]application.Line, 0, len(form.Items))
	for _, item := range form.Items {
		lines = append(lines, application.Line{ProductID: publicid.Normalize(item.ProductID), Quantity: item.Quantity})
	}

	placed, err := application.PlaceOrder(r, auth.UserID(r), lines)
	if unavailable, ok := errors.AsType[*catalog.ProductUnavailable](err); ok {
		return web.Invalid("items", unavailable.Message)
	}
	if err != nil {
		return web.Fail(err)
	}

	return api.Created(r, "Pesanan berhasil dibuat.", newOrderResource(r)(placed))
}
