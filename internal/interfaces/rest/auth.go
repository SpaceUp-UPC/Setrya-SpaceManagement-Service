package rest

import (
	"errors"
	"net/http"

	"github.com/SpaceUp-UPC/Setrya-SpaceManagement-Service/internal/infrastructure/iam"
)

func authenticateRequest(w http.ResponseWriter, r *http.Request, client iam.Client, requiredRole string) (iam.User, []iam.User, bool) {
	users, err := client.AuthenticatedUsers(r.Context(), r.Header.Get("Authorization"))
	if errors.Is(err, iam.ErrUnauthorized) {
		http.Error(w, "valid bearer token required", http.StatusUnauthorized)
		return iam.User{}, nil, false
	}
	if err != nil {
		http.Error(w, "IAM is unavailable", http.StatusServiceUnavailable)
		return iam.User{}, nil, false
	}

	user, err := iam.Identity(users, r.Header.Get("Authorization"))
	if err != nil {
		http.Error(w, "authenticated user not found in IAM", http.StatusUnauthorized)
		return iam.User{}, nil, false
	}
	if requiredRole != "" && !iam.HasRole(user, requiredRole) {
		http.Error(w, "user role is not allowed for this operation", http.StatusForbidden)
		return iam.User{}, nil, false
	}
	return user, users, true
}
