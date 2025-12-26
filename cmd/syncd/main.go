package main

import (
	"context"
	"log"
	"time"

	"github.com/keithyin/ecology2ldap/internal/ecology"

	"github.com/keithyin/ecology2ldap/internal/ldap"

	"github.com/keithyin/ecology2ldap/internal/syncer"
)

func main() {
	eco := ecology.New(
		"https://oa.company.com",
		"app_id",
		"app_secret",
	)

	ldapClient, err := ldap.New(
		"ldap://127.0.0.1:389",
		"cn=sync,dc=company,dc=com",
		"password",
		"dc=company,dc=com",
		"ou=people",
	)
	if err != nil {
		log.Fatal(err)
	}

	s := syncer.New(eco, ldapClient)

	for {
		if err := s.Run(context.Background()); err != nil {
			log.Println("sync error:", err)
		}
		time.Sleep(5 * time.Minute)
	}
}
