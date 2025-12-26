package diff

import (
	"github.com/go-ldap/ldap/v3"

	"github.com/keithyin/ecology2ldap/internal/model"
)

type Type int

const (
	None Type = iota
	Create
	Update
	Disable
)

func Compare(src model.User, dst *ldap.Entry) Type {
	if dst == nil {
		return Create
	}
	if !src.Active {
		return Disable
	}
	if dst.GetAttributeValue("cn") != src.Name ||
		dst.GetAttributeValue("mail") != src.Email {
		return Update
	}
	return None
}
