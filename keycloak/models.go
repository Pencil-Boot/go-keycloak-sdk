package keycloak

import (
	"github.com/Pencil-Boot/go-keycloak-sdk/internal/core/auth"
)

type ConfigBuilder struct {
	ServerURL    string
	Port         int
	Realm        string
	ClientID     string
	ClientSecret string
}

func (b ConfigBuilder) Build() *auth.Config {
	return auth.NewConfig(
		b.ServerURL,
		b.Port,
		b.Realm,
		b.ClientID,
		b.ClientSecret,
	)
}
