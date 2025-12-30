package servicelease

import (
	"CrediGest/internal/app"
	"CrediGest/internal/app/lease"
	"errors"
	"strings"
)

type LeaseService struct {
	repo lease.LeaseRepository
}

func NewLeaseService(repo lease.LeaseRepository) *LeaseService {
	return &LeaseService{
		repo: repo,
	}
}

func (s *LeaseService) GetAllLeases() ([]app.Lease, error) {
	return s.repo.GetAllLeases()
}

func (s *LeaseService) GetLeaseByID(id uint) (app.Lease, error) {
	if id == 0 {
		return app.Lease{}, errors.New("Id cannot be zero")
	}
	return s.repo.GetLeaseByID(id)
}

func (s *LeaseService) GetLeasesByAccountNumber(num string) ([]app.Lease, error) {
	if len(strings.TrimSpace(num)) == 0 {
		return nil, errors.New("Account number cannot be empty")
	}

	return s.repo.GetLeasesByAccountNumber(num)
}

func (s *LeaseService) GetByIdUser(id uint) ([]app.Lease, error) {
	if id == 0 {
		return nil, errors.New("Id cannot be zero")
	}

	return s.repo.GetByIdUser(id)
}

func (s *LeaseService) CreateLease(data app.Lease) (app.Lease, error) {
	err := lease.ValidateLease(data)
	if err != nil {
		return app.Lease{}, err
	}
	return s.repo.CreateLease(data)
}

func (s *LeaseService) UpdateLease(id uint, data app.Lease) (app.Lease, error) {
	if id == 0 {
		return app.Lease{}, errors.New("Id cannot be zero")
	}

	err := lease.ValidateLease(data)
	if err != nil {
		return app.Lease{}, err
	}

	return s.repo.UpdateLease(id, data)
}

func (s *LeaseService) UpdateLeaseUrl(id uint, url string) (app.Lease, error) {
	if id == 0 {
		return app.Lease{}, errors.New("Id cannot be zero")
	}

	if len(strings.TrimSpace(url)) == 0 {
		return app.Lease{}, errors.New("URL cannot be empty")
	}

	leaseData, err := s.repo.GetLeaseByID(id)

	if err != nil {
		return app.Lease{}, err
	}

	leaseData.UrlDocument = url

	return s.repo.UpdateLease(id, leaseData)
}
