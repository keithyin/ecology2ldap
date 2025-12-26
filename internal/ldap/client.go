package ldap

import (
	"fmt"

	"github.com/go-ldap/ldap/v3"

	"github.com/keithyin/ecology2ldap/internal/model"
)

type Client struct {
	conn     *ldap.Conn
	baseDN   string
	peopleOU string
}

func New(addr, bindDN, bindPassword, baseDN, peopleOU string) (*Client, error) {
	conn, err := ldap.DialURL(addr)
	if err != nil {
		return nil, err
	}

	if err := conn.Bind(bindDN, bindPassword); err != nil {
		return nil, err
	}

	return &Client{
		conn:     conn,
		baseDN:   baseDN,
		peopleOU: peopleOU,
	}, nil
}

func (c *Client) userDN(uid string) string {
	return fmt.Sprintf("uid=%s,%s,%s", uid, c.peopleOU, c.baseDN)
}

func (c *Client) GetUser(uid string) (*ldap.Entry, error) {
	req := ldap.NewSearchRequest(
		c.baseDN,
		ldap.ScopeWholeSubtree,
		ldap.NeverDerefAliases,
		0, 0, false,
		fmt.Sprintf("(uid=%s)", uid),
		[]string{"uid", "cn", "mail", "accountStatus"},
		nil,
	)

	res, err := c.conn.Search(req)
	if err != nil || len(res.Entries) == 0 {
		return nil, nil
	}

	return res.Entries[0], nil
}

func (c *Client) CreateUser(u model.User, password string) error {
	dn := c.userDN(u.UID)

	req := ldap.NewAddRequest(dn, nil)
	req.Attribute("objectClass", []string{
		"top", "person", "organizationalPerson", "inetOrgPerson",
	})
	req.Attribute("uid", []string{u.UID})
	req.Attribute("cn", []string{u.Name})
	req.Attribute("sn", []string{u.Name})
	req.Attribute("mail", []string{u.Email})
	req.Attribute("userPassword", []string{password})
	req.Attribute("accountStatus", []string{"active"})

	return c.conn.Add(req)
}

func (c *Client) UpdateUser(u model.User) error {
	req := ldap.NewModifyRequest(c.userDN(u.UID), nil)
	req.Replace("cn", []string{u.Name})
	req.Replace("sn", []string{u.Name})
	req.Replace("mail", []string{u.Email})
	return c.conn.Modify(req)
}

func (c *Client) DisableUser(uid string) error {
	req := ldap.NewModifyRequest(c.userDN(uid), nil)
	req.Replace("accountStatus", []string{"disabled"})
	return c.conn.Modify(req)
}
