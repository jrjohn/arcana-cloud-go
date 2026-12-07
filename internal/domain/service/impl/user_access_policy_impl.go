package impl

import (
	"github.com/jrjohn/arcana-cloud-go/internal/domain/entity"
	"github.com/jrjohn/arcana-cloud-go/internal/domain/service"
)

// userAccessPolicy implements service.UserAccessPolicy: owner or admin.
type userAccessPolicy struct{}

// NewUserAccessPolicy creates the owner-or-admin policy for user records.
func NewUserAccessPolicy() service.UserAccessPolicy {
	return userAccessPolicy{}
}

func (userAccessPolicy) CanViewUserByID(actor service.Actor, targetID uint) error {
	if actor.ID == 0 {
		return service.ErrForbidden
	}
	if actor.Role == entity.RoleAdmin || actor.ID == targetID {
		return nil
	}
	return service.ErrForbidden
}

func (userAccessPolicy) CanViewUserByUsername(actor service.Actor, username string) error {
	if actor.ID == 0 || actor.Username == "" {
		return service.ErrForbidden
	}
	if actor.Role == entity.RoleAdmin || actor.Username == username {
		return nil
	}
	return service.ErrForbidden
}
