package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/Pencil-Boot/go-keycloak-sdk/internal/core/user"
	"github.com/Pencil-Boot/go-pencil-boot-sdk/contracts"
)

type service struct {
	conf  *Config
	clock contracts.ClockProvider
}

func NewAuthService(conf *Config, clock contracts.ClockProvider) contracts.AuthProvider {
	return &service{
		conf:  conf,
		clock: clock,
	}
}

func (s *service) ValidateToken(ctx context.Context, token string) (contracts.User, error) {
	introspectURL := fmt.Sprintf(
		"%s:%d/realms/%s/protocol/openid-connect/token/introspect",
		s.conf.serverURL, s.conf.port, s.conf.realm,
	)

	data := url.Values{}
	data.Set("client_id", s.conf.clientID)
	data.Set("client_secret", s.conf.clientSecret)
	data.Set("token", token)

	resp, err := http.PostForm(introspectURL, data)
	if err != nil {
		return nil, fmt.Errorf("introspect failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response failed: %w", err)
	}

	var introspectResp IntrospectResponse
	if err := json.Unmarshal(body, &introspectResp); err != nil {
		return nil, fmt.Errorf("json unmarshal failed: %w", err)
	}

	if !introspectResp.Active {
		return nil, fmt.Errorf("token inactive")
	}

	if s.clock.Now().Unix() > introspectResp.Exp {
		return nil, fmt.Errorf("token expired")
	}

	return user.NewUser(
		introspectResp.Sub,
		introspectResp.Email,
		introspectResp.RealmAccess.Roles,
	), nil
}

func (s *service) Close(ctx context.Context) error {
	// execute shutdown tasks
	return nil
}

type IntrospectResponse struct {
	Active      bool   `json:"active"`
	Sub         string `json:"sub"`
	Email       string `json:"email"`
	RealmAccess struct {
		Roles []string `json:"roles"`
	} `json:"realm_access"`
	Exp int64 `json:"exp"`
}
