package keycloak

import (
	"context"
	"fmt"

	"github.com/Nerzal/gocloak/v13"
)

type Client struct {
	client *gocloak.GoCloak
	realm  string
	clientID string
	clientSecret string
}

func NewClient(url, realm, clientID, clientSecret string) *Client {
	return &Client{
		client: gocloak.NewClient(url),
		realm:  realm,
		clientID: clientID,
		clientSecret: clientSecret,
	}
}

func (c *Client) CreateUser(ctx context.Context, username, email, password, firstName, lastName string) (string, error) {
	token, err := c.client.LoginAdmin(ctx, "admin", "admin", c.realm)
	if err != nil {
		return "", fmt.Errorf("failed to login as admin: %w", err)
	}

	enabled := true
	user := gocloak.User{
		Username:  gocloak.StringP(username),
		Email:     gocloak.StringP(email),
		Enabled:   &enabled,
		FirstName: gocloak.StringP(firstName),
		LastName:  gocloak.StringP(lastName),
	}

	userID, err := c.client.CreateUser(ctx, token.AccessToken, c.realm, user)
	if err != nil {
		return "", fmt.Errorf("failed to create user: %w", err)
	}

	err = c.client.SetPassword(ctx, token.AccessToken, userID, c.realm, password, false)
	if err != nil {
		return "", fmt.Errorf("failed to set password: %w", err)
	}

	return userID, nil
}

func (c *Client) Login(ctx context.Context, username, password string) (*gocloak.JWT, error) {
	token, err := c.client.Login(ctx, c.clientID, c.clientSecret, c.realm, username, password)
	if err != nil {
		return nil, fmt.Errorf("failed to login: %w", err)
	}
	return token, nil
}

func (c *Client) VerifyToken(ctx context.Context, token string) (*gocloak.JWT, error) {
	result, err := c.client.RetrospectToken(ctx, token, c.clientID, c.clientSecret, c.realm)
	if err != nil {
		return nil, fmt.Errorf("failed to verify token: %w", err)
	}

	if !*result.Active {
		return nil, fmt.Errorf("token is not active")
	}

	return nil, nil
}
