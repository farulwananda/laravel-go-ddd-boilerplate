// Package catalog is the public surface of the Catalog module: its permissions and the stock API the Order module
// uses. The rest of its implementation lives in the module's subpackages.
package catalog

const (
	PermissionView   = "catalog.view"
	PermissionManage = "catalog.manage"
)
