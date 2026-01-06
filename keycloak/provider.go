package keycloak

import (
	"github.com/Pencil-Boot/go-keycloak-sdk/internal/core/auth"
	pencilboot "github.com/Pencil-Boot/go-pencil-boot-sdk"
	"github.com/Pencil-Boot/go-pencil-boot-sdk/contracts"
)

func NewKeycloakProvider(config *auth.Config) contracts.AuthProvider {
	return auth.NewAuthService(
		config,
		pencilboot.ClockProvider(),
	)
}
