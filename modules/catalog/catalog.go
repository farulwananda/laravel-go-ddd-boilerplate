// Package catalog is the public surface of the Catalog module: what other modules may use. Its implementation
// lives in the module's subpackages.
package catalog

const (
	PermissionView   = "catalog.view"
	PermissionManage = "catalog.manage"
)
