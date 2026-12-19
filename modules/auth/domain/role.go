package domain

import (
	"slices"

	"app/modules/catalog"
	"app/modules/order"
	"app/modules/payment"
)

const (
	// PermissionAccessBackoffice is required for every backoffice route.
	PermissionAccessBackoffice = "backoffice.access"
	PermissionViewUsers        = "users.view"
	PermissionManageUsers      = "users.manage"
)

// Role is a backoffice role. Customers have no role. Code checks permissions, never roles; the super admin differs
// from an admin only in who may grant or take away the super admin role (application.AssignRoles).
type Role string

const (
	SuperAdmin     Role = "super-admin"
	Admin          Role = "admin"
	CatalogManager Role = "catalog-manager"
	Support        Role = "support"
)

// Roles lists every role.
var Roles = []Role{SuperAdmin, Admin, CatalogManager, Support}

// AllPermissions lists every permission of every module.
var AllPermissions = []string{
	PermissionAccessBackoffice, PermissionViewUsers, PermissionManageUsers,
	catalog.PermissionView, catalog.PermissionManage,
	order.PermissionView,
	payment.PermissionView,
}

// Permissions lists what the role may do.
func (r Role) Permissions() []string {
	switch r {
	case SuperAdmin, Admin:
		return slices.Clone(AllPermissions)
	case CatalogManager:
		return []string{PermissionAccessBackoffice, catalog.PermissionView, catalog.PermissionManage}
	case Support:
		return []string{PermissionAccessBackoffice, PermissionViewUsers, catalog.PermissionView, order.PermissionView, payment.PermissionView}
	default:
		return nil
	}
}

func (r Role) IsValid() bool {
	return slices.Contains(Roles, r)
}
