package rest

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/SpaceUp-UPC/Setrya-SpaceManagement-Service/internal/application"
	"github.com/SpaceUp-UPC/Setrya-SpaceManagement-Service/internal/infrastructure/iam"
)

type OwnerSpacesHandler struct {
	App application.Service
	IAM iam.Client
}

func (h OwnerSpacesHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/api/v1/owners/")
	if !strings.HasSuffix(path, "/spaces") {
		http.NotFound(w, r)
		return
	}
	ownerID := strings.TrimSuffix(path, "/spaces")
	ownerID = strings.Trim(ownerID, "/")
	if ownerID == "" || strings.Contains(ownerID, "/") {
		http.Error(w, "ownerId is required", http.StatusBadRequest)
		return
	}

	user, _, ok := authenticateRequest(w, r, h.IAM, "HOME_OWNER")
	if !ok {
		return
	}
	if ownerID != strconv.FormatInt(user.ID, 10) {
		http.Error(w, "spaces can only be listed for the authenticated owner", http.StatusForbidden)
		return
	}

	spaces, err := h.App.List(r.Context(), ownerID)
	if err != nil {
		http.Error(w, "could not retrieve owner spaces", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(spaces)
}

