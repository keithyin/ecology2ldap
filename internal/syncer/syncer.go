package syncer

import (
	"context"
	"log"

	"github.com/keithyin/ecology2ldap/internal/diff"
	"github.com/keithyin/ecology2ldap/internal/ecology"
	"github.com/keithyin/ecology2ldap/internal/ldap"
	"github.com/keithyin/ecology2ldap/internal/password"
)

type Syncer struct {
	eco  *ecology.Client
	ldap *ldap.Client
}

func New(eco *ecology.Client, ldap *ldap.Client) *Syncer {
	return &Syncer{eco: eco, ldap: ldap}
}

func (s *Syncer) Run(ctx context.Context) error {
	users, err := s.eco.ListUsers(ctx)
	if err != nil {
		return err
	}

	for _, u := range users {
		entry, _ := s.ldap.GetUser(u.UID)
		action := diff.Compare(u, entry)

		switch action {
		case diff.Create:
			pwd, _ := password.Generate()
			log.Printf("CREATE %s", u.UID)
			_ = s.ldap.CreateUser(u, pwd)
		case diff.Update:
			log.Printf("UPDATE %s", u.UID)
			_ = s.ldap.UpdateUser(u)
		case diff.Disable:
			log.Printf("DISABLE %s", u.UID)
			_ = s.ldap.DisableUser(u.UID)
		}
	}

	return nil
}
