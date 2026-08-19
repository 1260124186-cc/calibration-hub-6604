package store

import "calibration-hub/internal/domain"

type Repository interface {
	CreatePlan(domain.CalibrationPlan) error
	GetPlan(string) (domain.CalibrationPlan, error)
	UpdatePlan(domain.CalibrationPlan) error
	ListPlans() []domain.CalibrationPlan
	GetDevice(string) (domain.DeviceProfile, error)
	ListDevices() []domain.DeviceProfile
	SaveObservation(domain.Observation) error
	ListObservations(string) []domain.Observation
	ClearObservations(string) error
	SaveReview(domain.Review) error
	GetReview(string) (domain.Review, error)
}
