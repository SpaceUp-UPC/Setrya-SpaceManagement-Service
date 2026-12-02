package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/SpaceUp-UPC/Setrya-SpaceManagement-Service/internal/domain"
)

type SpaceRepository interface {
	Save(context.Context, domain.Space) error
	Find(context.Context, string) (domain.Space, error)
	ByOwner(context.Context, string) ([]domain.Space, error)
	Delete(context.Context, string) error
}

type DeviceRepository interface {
	LinkDevice(context.Context, domain.LinkedIoTDevice) error
	DevicesBySpace(context.Context, string) ([]domain.LinkedIoTDevice, error)
	DeactivateDevice(context.Context, string, string) error
}

type ReviewRepository interface {
	SaveReview(context.Context, domain.Review) error
	FindReview(context.Context, string) (domain.Review, error)
	ReviewsBySpace(context.Context, string) ([]domain.Review, error)
}

type InstallationRepository interface {
	CreateInstallationRequest(context.Context, domain.InstallationRequest) error
	RequestsByClient(context.Context, int64) ([]domain.InstallationRequest, error)
	RequestsByImplementer(context.Context, int64) ([]domain.InstallationRequest, error)
	DecideInstallationRequest(context.Context, string, int64, bool, time.Time) (domain.InstallationRequest, error)
	InstallationsByImplementer(context.Context, int64) ([]domain.Installation, error)
}

var ErrNotFound = errors.New("space not found")
var ErrDeviceNotFound = errors.New("linked device not found")
var ErrInstallationRequestNotFound = errors.New("installation request not found")
var ErrInstallationRequestAlreadyDecided = errors.New("installation request is no longer pending")
var ErrInstallationRequestForbidden = errors.New("installation request belongs to another implementer")
var ErrSpaceNotOwned = errors.New("space does not belong to the authenticated client")
var ErrSpaceUnavailable = errors.New("space is not available for installation")

type Service struct {
	Spaces         SpaceRepository
	DevicesRepo    DeviceRepository
	ReviewsRepo    ReviewRepository
	Installations InstallationRepository
}

func (s Service) Create(ctx context.Context, space domain.Space) error {
	return s.Spaces.Save(ctx, space)
}

func (s Service) Get(ctx context.Context, id string) (domain.Space, error) {
	return s.Spaces.Find(ctx, id)
}

func (s Service) List(ctx context.Context, ownerID string) ([]domain.Space, error) {
	return s.Spaces.ByOwner(ctx, ownerID)
}

func (s Service) Update(ctx context.Context, id, name, description string, location domain.Location, dimensions domain.Dimensions) error {
	space, err := s.Get(ctx, id)
	if err != nil {
		return err
	}
	if err := space.Update(name, description, location, dimensions); err != nil {
		return err
	}
	return s.Spaces.Save(ctx, space)
}

func (s Service) SetStatus(ctx context.Context, id string, active bool) error {
	space, err := s.Get(ctx, id)
	if err != nil {
		return err
	}
	if active {
		space.Publish()
	} else {
		space.Pause()
	}
	return s.Spaces.Save(ctx, space)
}

func (s Service) Delete(ctx context.Context, id string) error {
	return s.Spaces.Delete(ctx, id)
}

func (s Service) LinkDevice(ctx context.Context, device domain.LinkedIoTDevice) error {
	if _, err := s.Get(ctx, device.SpaceID); err != nil {
		return err
	}
	return s.DevicesRepo.LinkDevice(ctx, device)
}

func (s Service) Devices(ctx context.Context, spaceID string) ([]domain.LinkedIoTDevice, error) {
	if _, err := s.Get(ctx, spaceID); err != nil {
		return nil, err
	}
	return s.DevicesRepo.DevicesBySpace(ctx, spaceID)
}

func (s Service) DeactivateDevice(ctx context.Context, spaceID, deviceID string) error {
	if _, err := s.Get(ctx, spaceID); err != nil {
		return err
	}
	return s.DevicesRepo.DeactivateDevice(ctx, spaceID, deviceID)
}

func (s Service) AddReview(ctx context.Context, review domain.Review) error {
	space, err := s.Get(ctx, review.SpaceID)
	if err != nil {
		return err
	}
	if space.Status != domain.StatusActive {
		return errors.New("only active spaces can receive reviews")
	}
	return s.ReviewsRepo.SaveReview(ctx, review)
}

func (s Service) Reviews(ctx context.Context, spaceID string) ([]domain.Review, error) {
	if _, err := s.Get(ctx, spaceID); err != nil {
		return nil, err
	}
	return s.ReviewsRepo.ReviewsBySpace(ctx, spaceID)
}

func (s Service) CreateInstallationRequest(ctx context.Context, request domain.InstallationRequest) error {
	space, err := s.Get(ctx, request.SpaceID)
	if err != nil {
		return err
	}
	if space.OwnerID != fmt.Sprint(request.ClientID) {
		return ErrSpaceNotOwned
	}
	if space.Status != domain.StatusActive {
		return ErrSpaceUnavailable
	}
	return s.Installations.CreateInstallationRequest(ctx, request)
}

func (s Service) ClientInstallationRequests(ctx context.Context, clientID int64) ([]domain.InstallationRequest, error) {
	return s.Installations.RequestsByClient(ctx, clientID)
}

func (s Service) ImplementerInstallationRequests(ctx context.Context, implementerID int64) ([]domain.InstallationRequest, error) {
	return s.Installations.RequestsByImplementer(ctx, implementerID)
}

func (s Service) DecideInstallationRequest(
	ctx context.Context,
	requestID string,
	implementerID int64,
	accepted bool,
) (domain.InstallationRequest, error) {
	return s.Installations.DecideInstallationRequest(ctx, requestID, implementerID, accepted, time.Now().UTC())
}

func (s Service) ImplementerInstallations(ctx context.Context, implementerID int64) ([]domain.Installation, error) {
	return s.Installations.InstallationsByImplementer(ctx, implementerID)
}
