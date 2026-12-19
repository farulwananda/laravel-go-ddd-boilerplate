package catalog

import (
	"context"
	"fmt"
	"maps"
	"net/http"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/modules/catalog/domain"
)

// ProductSnapshot holds product details frozen at the moment another module used them (for example an order line).
type ProductSnapshot struct {
	ID       int64
	PublicID string
	Name     string
	Price    int64
}

// ProductUnavailable means a product can no longer be ordered: it is gone, hidden, or short of stock. Its message
// is safe to show the customer.
type ProductUnavailable struct {
	Message string
}

func (e *ProductUnavailable) Error() string   { return e.Message }
func (e *ProductUnavailable) StatusCode() int { return http.StatusUnprocessableEntity }

func productGone() *ProductUnavailable {
	return &ProductUnavailable{Message: "Ada produk yang sudah tidak tersedia. Muat ulang halaman lalu pilih lagi."}
}

func insufficientStock(name string, available int) *ProductUnavailable {
	return &ProductUnavailable{Message: fmt.Sprintf("Stok %s tinggal %d.", name, available)}
}

// ReserveStock takes the given quantities (product public id => quantity) out of stock, all or nothing, and returns
// a snapshot of each product keyed by its public id. Rows are locked in public id order, so two orders never wait
// on each other.
func ReserveStock(ctx context.Context, quantities map[string]int) (map[string]ProductSnapshot, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (map[string]ProductSnapshot, error) {
		ids := slices.Sorted(maps.Keys(quantities))
		products, err := domain.Active(model.Query[domain.Product]()).WhereIn("public_id", ids).OrderBy("public_id").LockForUpdate().Get(ctx)
		if err != nil {
			return nil, err
		}
		byID := make(map[string]domain.Product, len(products))
		for _, product := range products {
			byID[product.PublicID] = product
		}

		snapshots := make(map[string]ProductSnapshot, len(ids))
		for _, id := range ids {
			product, ok := byID[id]
			if !ok {
				return nil, productGone()
			}
			if product.Stock < quantities[id] {
				return nil, insufficientStock(product.Name, product.Stock)
			}
			if _, err := model.Query[domain.Product]().WhereEq("id", product.ID).Decrement(ctx, "stock", int64(quantities[id])); err != nil {
				return nil, err
			}
			snapshots[id] = ProductSnapshot{ID: product.ID, PublicID: product.PublicID, Name: product.Name, Price: product.Price}
		}

		return snapshots, nil
	})
}

// ReleaseStock puts reserved quantities back in stock (an order that was not paid). Products deleted since are
// skipped.
func ReleaseStock(ctx context.Context, quantities map[string]int) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		for _, id := range slices.Sorted(maps.Keys(quantities)) {
			if _, err := model.Query[domain.Product]().WhereEq("public_id", id).Increment(ctx, "stock", int64(quantities[id])); err != nil {
				return err
			}
		}

		return nil
	})
}
