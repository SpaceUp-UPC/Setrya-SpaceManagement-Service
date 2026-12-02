package iam

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

var ErrUnauthorized = errors.New("IAM rejected the bearer token")
var ErrUnavailable = errors.New("IAM is unavailable")

type User struct {
	ID       int64    `json:"id"`
	Username string   `json:"username"`
	Roles    []string `json:"roles"`
}

type Client struct {
	BaseURL string
	HTTP    *http.Client
}

// AuthenticatedUsers asks IAM to validate the bearer token and returns its
// authenticated user directory. The subject is only trusted after IAM accepts
// the same token on its protected GET /api/v1/users endpoint.
func (c Client) AuthenticatedUsers(ctx context.Context, authorization string) ([]User, error) {
	if !strings.HasPrefix(authorization, "Bearer ") || strings.TrimSpace(strings.TrimPrefix(authorization, "Bearer ")) == "" {
		return nil, ErrUnauthorized
	}
	if strings.TrimSpace(c.BaseURL) == "" {
		return nil, ErrUnavailable
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(c.BaseURL, "/")+"/api/v1/users", nil)
	if err != nil {
		return nil, ErrUnavailable
	}
	request.Header.Set("Authorization", authorization)
	request.Header.Set("Accept", "application/json")

	client := c.HTTP
	if client == nil {
		client = http.DefaultClient
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, ErrUnavailable
	}
	defer response.Body.Close()

	if response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden {
		return nil, ErrUnauthorized
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, fmt.Errorf("%w: IAM returned HTTP %d", ErrUnavailable, response.StatusCode)
	}

	var users []User
	if err := json.NewDecoder(response.Body).Decode(&users); err != nil {
		return nil, fmt.Errorf("%w: invalid users response", ErrUnavailable)
	}
	return users, nil
}

// Subject extracts only the username from the JWT payload. Call this only
// after AuthenticatedUsers has succeeded; IAM has already validated the token.
func Subject(token string) (string, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return "", ErrUnauthorized
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", ErrUnauthorized
	}
	var claims struct {
		Subject string `json:"sub"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil || strings.TrimSpace(claims.Subject) == "" {
		return "", ErrUnauthorized
	}
	return claims.Subject, nil
}

func Identity(users []User, authorization string) (User, error) {
	token := strings.TrimPrefix(authorization, "Bearer ")
	subject, err := Subject(token)
	if err != nil {
		return User{}, err
	}
	for _, user := range users {
		if user.Username == subject {
			return user, nil
		}
	}
	return User{}, ErrUnauthorized
}

func HasRole(user User, role string) bool {
	for _, candidate := range user.Roles {
		if strings.EqualFold(candidate, role) {
			return true
		}
	}
	return false
}
