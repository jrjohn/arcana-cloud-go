package service

import (
	"errors"

	"github.com/jrjohn/arcana-cloud-go/internal/domain/entity"
)

// ErrForbidden is returned when the caller is authenticated but may not access the resource.
var ErrForbidden = errors.New("forbidden")

// Actor is the authenticated caller an authorization decision is made for.
type Actor struct {
	ID       uint
	Username string
	Role     entity.UserRole
}

// UserAccessPolicy decides who may read a user-scoped record.
// Decisions are made from the caller identity and the requested key only, before
// any lookup, so a denied caller cannot learn whether the target exists.
type UserAccessPolicy interface {
	// CanViewUserByID allows the owner or an admin; otherwise ErrForbidden.
	CanViewUserByID(actor Actor, targetID uint) error
	// CanViewUserByUsername allows the owner or an admin; otherwise ErrForbidden.
	CanViewUserByUsername(actor Actor, username string) error
}
