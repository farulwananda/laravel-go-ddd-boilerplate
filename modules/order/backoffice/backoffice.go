// Package backoffice is the Order module's backoffice channel: staff read every customer's orders.
package backoffice

import (
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/modules/auth"
	"app/modules/order"
	"app/modules/order/domain"
	"app/shared/api"
)

func Routes(route *routing.Router) {
	viewers := route.Middleware(auth.RequirePermission{Permission: order.PermissionView})
	viewers.Get("/orders", listOrders).Name("orders.index")
	viewers.Get("/orders/{order}", showOrder).Name("orders.show")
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
	UserID      string         `json:"user_id"`
	Status      domain.Status  `json:"status"`
	TotalAmount int64          `json:"total_amount"`
	ItemsCount  *int           `json:"items_count,omitzero"`
	Items       []itemResource `json:"items,omitzero"`
	ExpiresAt   string         `json:"expires_at"`
	PaidAt      *string        `json:"paid_at"`
	CreatedAt   string         `json:"created_at"`
	UpdatedAt   string         `json:"updated_at"`
}

func newOrderResource(r *web.Request) func(domain.Order) orderResource {
	now := date.Now(r)

	return func(o domain.Order) orderResource {
		resource := orderResource{
			ID: o.PublicID, Number: o.Number, UserID: o.UserPublicID, Status: o.CurrentStatus(now),
			TotalAmount: o.TotalAmount, ItemsCount: o.ItemsCount, ExpiresAt: api.Time(o.ExpiresAt),
			PaidAt: api.OptionalTime(o.PaidAt), CreatedAt: api.Time(o.CreatedAt), UpdatedAt: api.Time(o.UpdatedAt),
		}
		if o.Items != nil {
			resource.Items = api.Map(o.Items, newItemResource)
		}

		return resource
	}
}

// listOrders answers every customer's orders. Filters: `status` (as customers see it), `user_id`, `search` (order
// number).
func listOrders(r *web.Request) *web.Response {
	query := r.URL.Query()
	status := domain.Status(query.Get("status"))
	userID := query.Get("user_id")
	search := strings.TrimSpace(query.Get("search"))
	now := date.Now(r)

	orders := model.Query[domain.Order]().
		WithCount("items").
		When(status.IsValid(), func(q *model.Builder[domain.Order]) *model.Builder[domain.Order] {
			return domain.WhereCurrentStatus(q, status, now)
		}).
		When(userID != "", func(q *model.Builder[domain.Order]) *model.Builder[domain.Order] {
			return q.WhereEq("user_public_id", userID)
		}).
		When(search != "", func(q *model.Builder[domain.Order]) *model.Builder[domain.Order] {
			return q.WhereContains("number", search)
		}).
		OrderByDesc("id")

	return api.Paginated(r, orders, api.Each(newOrderResource(r)))
}

func showOrder(r *web.Request) *web.Response {
	found, err := model.Query[domain.Order]().With("items").WhereEq("public_id", r.PathValue("order")).First(r)
	if err != nil {
		return web.Fail(err)
	}

	return api.OK(r, newOrderResource(r)(found))
}
