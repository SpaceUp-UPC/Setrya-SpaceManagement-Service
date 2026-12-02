package domain

import (
	"errors"
	"strings"
	"time"
)

type InstallationRequestStatus string

const (
	InstallationRequestPending  InstallationRequestStatus = "pending"
	InstallationRequestAccepted InstallationRequestStatus = "accepted"
	InstallationRequestRejected InstallationRequestStatus = "rejected"
)

type InstallationRequest struct {
	ID            string                    `json:"id"`
	ClientID      int64                     `json:"clientId"`
	ImplementerID int64                     `json:"implementerId"`
	SpaceID       string                    `json:"spaceId"`
	Details       string                    `json:"details"`
	Status        InstallationRequestStatus `json:"status"`
	CreatedAt     time.Time                 `json:"createdAt"`
	UpdatedAt     time.Time                 `json:"updatedAt"`
}

func NewInstallationRequest(id string, clientID, implementerID int64, spaceID, details string) (InstallationRequest, error) {
	if strings.TrimSpace(id) == "" || strings.TrimSpace(spaceID) == "" {
		return InstallationRequest{}, errors.New("id y spaceId son requeridos")
	}
	if clientID <= 0 || implementerID <= 0 || clientID == implementerID {
		return InstallationRequest{}, errors.New("clientId e implementerId deben ser válidos y distintos")
	}
	now := time.Now().UTC()
	return InstallationRequest{
		ID: id, ClientID: clientID, ImplementerID: implementerID,
		SpaceID: spaceID, Details: strings.TrimSpace(details),
		Status: InstallationRequestPending, CreatedAt: now, UpdatedAt: now,
	}, nil
}

type Installation struct {
	ID            string    `json:"id"`
	RequestID     string    `json:"requestId"`
	ClientID      int64     `json:"clientId"`
	ImplementerID int64     `json:"implementerId"`
	SpaceID       string    `json:"spaceId"`
	Details       string    `json:"details"`
	InstalledAt   time.Time `json:"installedAt"`
}
