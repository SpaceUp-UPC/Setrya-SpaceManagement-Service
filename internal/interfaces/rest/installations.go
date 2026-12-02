package rest

import (
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"strings"

	"github.com/SpaceUp-UPC/Setrya-SpaceManagement-Service/internal/application"
	"github.com/SpaceUp-UPC/Setrya-SpaceManagement-Service/internal/domain"
	"github.com/SpaceUp-UPC/Setrya-SpaceManagement-Service/internal/infrastructure/iam"
)

type InstallationHandler struct {
	App application.Service
	IAM iam.Client
}

type clientInstallations struct {
	ClientID       int64                  `json:"clientId"`
	ClientUsername string                 `json:"clientUsername,omitempty"`
	Installations  []domain.Installation `json:"installations"`
}

func (h InstallationHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimSuffix(r.URL.Path, "/")
	switch {
	case path == "/api/v1/installation-requests" && r.Method == http.MethodPost:
		h.createRequest(w, r)
	case path == "/api/v1/owners/me/installation-requests" && r.Method == http.MethodGet:
		h.listClientRequests(w, r)
	case path == "/api/v1/implementers/me/installation-requests" && r.Method == http.MethodGet:
		h.listImplementerRequests(w, r)
	case path == "/api/v1/implementers/me/installations" && r.Method == http.MethodGet:
		h.listImplementerInstallations(w, r)
	case strings.HasPrefix(path, "/api/v1/installation-requests/") && strings.HasSuffix(path, "/decision") && r.Method == http.MethodPatch:
		h.decideRequest(w, r, strings.TrimSuffix(strings.TrimPrefix(path, "/api/v1/installation-requests/"), "/decision"))
	default:
		http.Error(w, "not found", http.StatusNotFound)
	}
}

func (h InstallationHandler) createRequest(w http.ResponseWriter, r *http.Request) {
	user, users, ok := authenticateRequest(w, r, h.IAM, "HOME_OWNER")
	if !ok { return }

	var body struct {
		SpaceID       string `json:"spaceId"`
		ImplementerID int64  `json:"implementerId"`
		Details       string `json:"details"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	implementerFound := false
	for _, candidate := range users {
		if candidate.ID == body.ImplementerID && iam.HasRole(candidate, "IMPLEMENTER") {
			implementerFound = true
			break
		}
	}
	if !implementerFound {
		http.Error(w, "implementerId must identify an IAM user with IMPLEMENTER role", http.StatusBadRequest)
		return
	}

	id, err := newID()
	if err != nil {
		http.Error(w, "could not create request id", http.StatusInternalServerError)
		return
	}
	request, err := domain.NewInstallationRequest(id, user.ID, body.ImplementerID, body.SpaceID, body.Details)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := h.App.CreateInstallationRequest(r.Context(), request); err != nil {
		h.spaceError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Location", "/api/v1/installation-requests/"+request.ID)
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(request)
}

func (h InstallationHandler) listClientRequests(w http.ResponseWriter, r *http.Request) {
	user, _, ok := authenticateRequest(w, r, h.IAM, "HOME_OWNER")
	if !ok { return }
	requests, err := h.App.ClientInstallationRequests(r.Context(), user.ID)
	if err != nil { http.Error(w, "could not retrieve installation requests", http.StatusInternalServerError); return }
	writeJSON(w, http.StatusOK, requests)
}

func (h InstallationHandler) listImplementerRequests(w http.ResponseWriter, r *http.Request) {
	user, _, ok := authenticateRequest(w, r, h.IAM, "IMPLEMENTER")
	if !ok {
		return
	}
	statusFilter := r.URL.Query().Get("status")
	if statusFilter != "" && statusFilter != string(domain.InstallationRequestPending) &&
		statusFilter != string(domain.InstallationRequestAccepted) &&
		statusFilter != string(domain.InstallationRequestRejected) {
		http.Error(w, "status must be pending, accepted or rejected", http.StatusBadRequest)
		return
	}
	requests, err := h.App.ImplementerInstallationRequests(r.Context(), user.ID)
	if err != nil {
		http.Error(w, "could not retrieve installation requests", http.StatusInternalServerError)
		return
	}
	if statusFilter != "" {
		pending := requests[:0]
		for _, request := range requests {
			if string(request.Status) == statusFilter {
				pending = append(pending, request)
			}
		}
		requests = pending
	}
	writeJSON(w, http.StatusOK, requests)
}

func (h InstallationHandler) decideRequest(w http.ResponseWriter, r *http.Request, requestID string) {
	user, _, ok := authenticateRequest(w, r, h.IAM, "IMPLEMENTER")
	if !ok {
		return
	}
	if requestID == "" || strings.Contains(requestID, "/") {
		http.NotFound(w, r)
		return
	}

	var body struct {
		Decision string `json:"decision"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	var accepted bool
	switch strings.ToLower(strings.TrimSpace(body.Decision)) {
	case "accept", "accepted":
		accepted = true
	case "reject", "rejected":
		accepted = false
	default:
		http.Error(w, "decision must be accept or reject", http.StatusBadRequest)
		return
	}
	request, err := h.App.DecideInstallationRequest(r.Context(), requestID, user.ID, accepted)
	if err != nil {
		switch {
		case errors.Is(err, application.ErrInstallationRequestNotFound):
			http.NotFound(w, r)
		case errors.Is(err, application.ErrInstallationRequestForbidden):
			http.Error(w, "request belongs to another implementer", http.StatusForbidden)
		case errors.Is(err, application.ErrInstallationRequestAlreadyDecided):
			http.Error(w, "request was already decided", http.StatusConflict)
		default:
			http.Error(w, "could not decide installation request", http.StatusInternalServerError)
		}
		return
	}
	writeJSON(w, http.StatusOK, request)
}

func (h InstallationHandler) listImplementerInstallations(w http.ResponseWriter, r *http.Request) {
	user, users, ok := authenticateRequest(w, r, h.IAM, "IMPLEMENTER")
	if !ok { return }
	installations, err := h.App.ImplementerInstallations(r.Context(), user.ID)
	if err != nil { http.Error(w, "could not retrieve installations", http.StatusInternalServerError); return }

	usernames := make(map[int64]string, len(users))
	for _, candidate := range users {
		usernames[candidate.ID] = candidate.Username
	}
	groups := make(map[int64][]domain.Installation)
	for _, installation := range installations {
		groups[installation.ClientID] = append(groups[installation.ClientID], installation)
	}
	clientIDs := make([]int64, 0, len(groups))
	for clientID := range groups { clientIDs = append(clientIDs, clientID) }
	sort.Slice(clientIDs, func(i, j int) bool { return clientIDs[i] < clientIDs[j] })

	result := make([]clientInstallations, 0, len(clientIDs))
	for _, clientID := range clientIDs {
		result = append(result, clientInstallations{
			ClientID:       clientID,
			ClientUsername: usernames[clientID],
			Installations:  groups[clientID],
		})
	}
	writeJSON(w, http.StatusOK, result)
}

func (h InstallationHandler) spaceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, application.ErrNotFound): http.Error(w, "space not found", http.StatusNotFound)
	case errors.Is(err, application.ErrSpaceNotOwned): http.Error(w, "space does not belong to authenticated user", http.StatusForbidden)
	case errors.Is(err, application.ErrSpaceUnavailable): http.Error(w, "space is not active", http.StatusConflict)
	default: http.Error(w, "could not create installation request", http.StatusInternalServerError)
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

