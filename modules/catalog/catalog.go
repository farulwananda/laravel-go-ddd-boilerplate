// Package catalog is the public surface of the Catalog module: its permissions and the stock API the Order module
// uses. Its implementation lives in the module's subpackages.
package catalog

import (
	"context"

	"app/modules/catalog/domain"
)

const (
	PermissionView   = "catalog.view"
	PermissionManage = "catalog.manage"
)

// ProductSnapshot holds product details frozen at the moment another module used them (for example an order line).
type ProductSnapshot = domain.ProductSnapshot

// ProductUnavailable means a product can no longer be ordered; its message is safe to show the customer.
type ProductUnavailable = domain.ProductUnavailable

// ReserveStock takes the given quantities (product public id => quantity) out of stock, all or nothing. It fails
// with *ProductUnavailable when a product is gone, hidden, or short of stock.
func ReserveStock(ctx context.Context, quantities map[string]int) (map[string]ProductSnapshot, error) {
	return domain.ReserveStock(ctx, quantities)
}

// ReleaseStock puts reserved quantities back in stock. Products deleted since are skipped.
func ReleaseStock(ctx context.Context, quantities map[string]int) error {
	return domain.ReleaseStock(ctx, quantities)
}
