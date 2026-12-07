package impl

import (
	"errors"
	"testing"

	"github.com/jrjohn/arcana-cloud-go/internal/domain/entity"
	"github.com/jrjohn/arcana-cloud-go/internal/domain/service"
)

func TestUserAccessPolicy(t *testing.T) {
	p := NewUserAccessPolicy()
	owner := service.Actor{ID: 1, Username: "alice", Role: entity.RoleUser}
	other := service.Actor{ID: 2, Username: "bob", Role: entity.RoleUser}
	admin := service.Actor{ID: 3, Username: "root", Role: entity.RoleAdmin}
	anon := service.Actor{}

	check := func(name string, got error, allowed bool) {
		t.Helper()
		if allowed && got != nil {
			t.Errorf("%s: got %v, want allowed", name, got)
		}
		if !allowed && !errors.Is(got, service.ErrForbidden) {
			t.Errorf("%s: got %v, want ErrForbidden", name, got)
		}
	}
	check("owner id", p.CanViewUserByID(owner, 1), true)
	check("other id", p.CanViewUserByID(other, 1), false)
	check("admin id", p.CanViewUserByID(admin, 1), true)
	check("anon id", p.CanViewUserByID(anon, 0), false)
	check("owner name", p.CanViewUserByUsername(owner, "alice"), true)
	check("other name", p.CanViewUserByUsername(other, "alice"), false)
	check("admin name", p.CanViewUserByUsername(admin, "alice"), true)
	check("anon name", p.CanViewUserByUsername(anon, ""), false)
}
