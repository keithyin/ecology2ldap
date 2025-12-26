package config

import "time"

type Config struct {
	Ecology EcologyConfig `mapstructure:"ecology"`
	LDAP    LDAPConfig    `mapstructure:"ldap"`
	Sync    SyncConfig    `mapstructure:"sync"`
}

type EcologyConfig struct {
	BaseURL   string `mapstructure:"base_url"`
	AppID     string `mapstructure:"app_id"`
	AppSecret string `mapstructure:"app_secret"`
}

type LDAPConfig struct {
	Addr         string `mapstructure:"addr"`
	BindDN       string `mapstructure:"bind_dn"`
	BindPassword string `mapstructure:"bind_password"`
	BaseDN       string `mapstructure:"base_dn"`
	PeopleOU     string `mapstructure:"people_ou"`
}

type SyncConfig struct {
	Interval        time.Duration `mapstructure:"interval"`
	DisableStrategy string        `mapstructure:"disable_strategy"`
}