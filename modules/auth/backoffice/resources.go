package backoffice

import (
	"app/modules/auth/domain"
	"app/shared/api"
)

type userResource struct {
	ID              string        `json:"id"`
	Name            string        `json:"name"`
	Email           string        `json:"email"`
	EmailVerifiedAt *string       `json:"email_verified_at"`
	Roles           []domain.Role `json:"roles"`
	HasPassword     bool          `json:"has_password"`
	GoogleLinked    bool          `json:"google_linked"`
	CreatedAt       string        `json:"created_at"`
	UpdatedAt       string        `json:"updated_at"`
}

func newUserResource(user domain.User, roles []domain.Role) userResource {
	if roles == nil {
		roles = []domain.Role{}
	}

	return userResource{
		ID:              user.PublicID,
		Name:            user.Name,
		Email:           user.Email,
		EmailVerifiedAt: api.OptionalTime(user.EmailVerifiedAt),
		Roles:           roles,
		HasPassword:     user.Password != nil,
		GoogleLinked:    user.GoogleID != nil,
		CreatedAt:       api.Time(user.CreatedAt),
		UpdatedAt:       api.Time(user.UpdatedAt),
	}
}
