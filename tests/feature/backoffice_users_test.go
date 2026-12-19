package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/modules/auth/domain"
	"app/tests"
)

func TestBackofficeNeedsTheBackofficePermission(t *testing.T) {
	client := tests.App(t)
	customer := client.Create(factories.User)

	client.GetJSON("/api/backoffice/v1/me").AssertUnauthorized()
	tests.SignIn(t, client, customer).GetJSON("/api/backoffice/v1/me").
		AssertForbidden().
		AssertJSONPath("success", false)
}

func TestStaffSeeTheirPermissions(t *testing.T) {
	client := tests.App(t)
	support := client.Create(factories.WithRole(domain.Support))

	tests.SignIn(t, client, support).GetJSON("/api/backoffice/v1/me").
		AssertOK().
		AssertJSONPath("data.roles", []string{"support"}).
		AssertJSONMatches(func(j *webtest.JSON) {
			j.Contains("data.permissions", "orders.view").Etc()
		})
}

func TestListingAndFilteringUsers(t *testing.T) {
	client := tests.App(t)
	admin := client.Create(factories.WithRole(domain.Admin))
	client.Create(factories.User, func(u *domain.User) { u.Name = "Rina Kopi" })
	client.Create(factories.User)

	staff := tests.SignIn(t, client, admin)
	staff.GetJSON("/api/backoffice/v1/users").
		AssertOK().
		AssertJSONCount("data", 3).
		AssertJSONPath("meta.total", 3)
	staff.GetJSON("/api/backoffice/v1/users?search=rina").AssertJSONCount("data", 1)
	staff.GetJSON("/api/backoffice/v1/users?role=admin").
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.id", admin.PublicID)
	staff.GetJSON("/api/backoffice/v1/users?per_page=1").
		AssertJSONCount("data", 1).
		AssertJSONPath("meta.last_page", 3)
}

func TestCatalogManagersCannotManageUsers(t *testing.T) {
	client := tests.App(t)
	manager := client.Create(factories.WithRole(domain.CatalogManager))

	tests.SignIn(t, client, manager).GetJSON("/api/backoffice/v1/users").AssertForbidden()
}

func TestShowingAUserByPublicID(t *testing.T) {
	client := tests.App(t)
	admin := client.Create(factories.WithRole(domain.Admin))
	user := client.Create(factories.User)

	staff := tests.SignIn(t, client, admin)
	staff.GetJSON("/api/backoffice/v1/users/"+user.PublicID).
		AssertOK().
		AssertJSONPath("data.email", user.Email).
		AssertJSONPath("data.roles", []string{})
	staff.GetJSON("/api/backoffice/v1/users/01ARZ3NDEKTSV4RRFFQ69G5FAV").AssertNotFound()
}

func TestAssigningRolesIsLogged(t *testing.T) {
	client := tests.App(t)
	admin := client.Create(factories.WithRole(domain.Admin))
	user := client.Create(factories.User)

	tests.SignIn(t, client, admin).PutJSON("/api/backoffice/v1/users/"+user.PublicID+"/roles", map[string]any{
		"roles": []string{"support"},
	}).
		AssertOK().
		AssertJSONPath("message", "Peran pengguna berhasil diperbarui.").
		AssertJSONPath("data.roles", []string{"support"})

	client.AssertDatabaseHas("activity_log", db.Values{"log_name": "auth", "event": "updated", "causer_id": admin.ID})
}

func TestAssigningRolesRejectsUnknownRoles(t *testing.T) {
	client := tests.App(t)
	admin := client.Create(factories.WithRole(domain.Admin))
	user := client.Create(factories.User)

	tests.SignIn(t, client, admin).PutJSON("/api/backoffice/v1/users/"+user.PublicID+"/roles", map[string]any{
		"roles": []string{"raja"},
	}).AssertUnprocessable().AssertSee("Peran yang dipilih tidak tersedia.")
}

func TestOnlySuperAdminsGrantSuperAdmin(t *testing.T) {
	client := tests.App(t)
	admin := client.Create(factories.WithRole(domain.Admin))
	user := client.Create(factories.User)

	tests.SignIn(t, client, admin).PutJSON("/api/backoffice/v1/users/"+user.PublicID+"/roles", map[string]any{
		"roles": []string{"super-admin"},
	}).
		AssertForbidden().
		AssertJSONPath("message", "Hanya super admin yang bisa mengubah peran super admin.")
}

func TestSuperAdminsCannotDemoteThemselves(t *testing.T) {
	client := tests.App(t)
	root := client.Create(factories.WithRole(domain.SuperAdmin))

	tests.SignIn(t, client, root).PutJSON("/api/backoffice/v1/users/"+root.PublicID+"/roles", map[string]any{
		"roles": []string{"admin"},
	}).
		AssertForbidden().
		AssertJSONPath("message", "Kamu tidak bisa melepas peran super admin dari akunmu sendiri.")
}
