package mysql

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"database/sql"
	"errors"
	"time"

	"github.com/SpaceUp-UPC/Setrya-SpaceManagement-Service/internal/application"
	"github.com/SpaceUp-UPC/Setrya-SpaceManagement-Service/internal/domain"
)

func (r Repository) CreateInstallationRequest(ctx context.Context, request domain.InstallationRequest) error {
	_, err := r.DB.ExecContext(ctx, `
		INSERT INTO installation_requests (
			id, client_id, implementer_id, space_id, details, status, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, request.ID, request.ClientID, request.ImplementerID, request.SpaceID,
		request.Details, request.Status, request.CreatedAt, request.UpdatedAt)
	return err
}

func (r Repository) RequestsByClient(ctx context.Context, clientID int64) ([]domain.InstallationRequest, error) {
	return r.installationRequests(ctx, `SELECT id, client_id, implementer_id, space_id, details, status, created_at, updated_at
		FROM installation_requests WHERE client_id = ? ORDER BY created_at DESC`, clientID)
}

func (r Repository) RequestsByImplementer(ctx context.Context, implementerID int64) ([]domain.InstallationRequest, error) {
	return r.installationRequests(ctx, `SELECT id, client_id, implementer_id, space_id, details, status, created_at, updated_at
		FROM installation_requests WHERE implementer_id = ? ORDER BY created_at DESC`, implementerID)
}

func (r Repository) installationRequests(ctx context.Context, query string, userID int64) ([]domain.InstallationRequest, error) {
	rows, err := r.DB.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	requests := []domain.InstallationRequest{}
	for rows.Next() {
		var request domain.InstallationRequest
		if err := rows.Scan(
			&request.ID, &request.ClientID, &request.ImplementerID, &request.SpaceID,
			&request.Details, &request.Status, &request.CreatedAt, &request.UpdatedAt,
		); err != nil {
			return nil, err
		}
		requests = append(requests, request)
	}
	return requests, rows.Err()
}

func (r Repository) DecideInstallationRequest(
	ctx context.Context,
	requestID string,
	implementerID int64,
	accepted bool,
	decidedAt time.Time,
) (domain.InstallationRequest, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return domain.InstallationRequest{}, err
	}
	defer tx.Rollback()

	var request domain.InstallationRequest
	err = tx.QueryRowContext(ctx, `
		SELECT id, client_id, implementer_id, space_id, details, status, created_at, updated_at
		FROM installation_requests WHERE id = ? FOR UPDATE
	`, requestID).Scan(
		&request.ID, &request.ClientID, &request.ImplementerID, &request.SpaceID,
		&request.Details, &request.Status, &request.CreatedAt, &request.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.InstallationRequest{}, application.ErrInstallationRequestNotFound
	}
	if err != nil {
		return domain.InstallationRequest{}, err
	}
	if request.ImplementerID != implementerID {
		return domain.InstallationRequest{}, application.ErrInstallationRequestForbidden
	}
	if request.Status != domain.InstallationRequestPending {
		return domain.InstallationRequest{}, application.ErrInstallationRequestAlreadyDecided
	}

	status := domain.InstallationRequestRejected
	if accepted {
		status = domain.InstallationRequestAccepted
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE installation_requests SET status = ?, updated_at = ? WHERE id = ?
	`, status, decidedAt, requestID); err != nil {
		return domain.InstallationRequest{}, err
	}
	if accepted {
		installationID, err := newUUID()
		if err != nil {
			return domain.InstallationRequest{}, err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO installations (
				id, request_id, client_id, implementer_id, space_id, details, installed_at
			) VALUES (?, ?, ?, ?, ?, ?, ?)
		`, installationID, request.ID, request.ClientID, request.ImplementerID,
			request.SpaceID, request.Details, decidedAt); err != nil {
			return domain.InstallationRequest{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return domain.InstallationRequest{}, err
	}

	request.Status = status
	request.UpdatedAt = decidedAt
	return request, nil
}

func (r Repository) InstallationsByImplementer(ctx context.Context, implementerID int64) ([]domain.Installation, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT id, request_id, client_id, implementer_id, space_id, details, installed_at
		FROM installations WHERE implementer_id = ? ORDER BY client_id, installed_at DESC
	`, implementerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	installations := []domain.Installation{}
	for rows.Next() {
		var installation domain.Installation
		if err := rows.Scan(
			&installation.ID, &installation.RequestID, &installation.ClientID,
			&installation.ImplementerID, &installation.SpaceID,
			&installation.Details, &installation.InstalledAt,
		); err != nil {
			return nil, err
		}
		installations = append(installations, installation)
	}
	return installations, rows.Err()
}

func newUUID() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", err
	}
	value[6] = (value[6] & 0x0f) | 0x40
	value[8] = (value[8] & 0x3f) | 0x80
	encoded := hex.EncodeToString(value[:])
	return encoded[:8] + "-" + encoded[8:12] + "-" + encoded[12:16] + "-" + encoded[16:20] + "-" + encoded[20:], nil
}

