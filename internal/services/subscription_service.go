package services

import (
	"go-subscription-service/internal/models"
	"go-subscription-service/internal/repositories"

	"github.com/google/uuid"
)

type SubscriptionService interface {
	Create(subscription models.Subscription) (models.Subscription, error)
	GetByID(id uuid.UUID) (models.Subscription, error)
	List() ([]models.Subscription, error)
	Update(id uuid.UUID, input models.SubscriptionInput) error
	Delete(id uuid.UUID) error
	GetTotalCost(userID, serviceName, startDateStr, endDateStr string) (int64, error)
}

type subscriptionService struct {
	repo repositories.SubscriptionRepository
}

func NewSubscriptionService(repo repositories.SubscriptionRepository) SubscriptionService {
	return &subscriptionService{repo: repo}
}

func (s *subscriptionService) Create(subscription models.Subscription) (models.Subscription, error) {
	return s.repo.Create(subscription)
}

func (s *subscriptionService) GetByID(id uuid.UUID) (models.Subscription, error) {
	return s.repo.GetByID(id)
}

func (s *subscriptionService) List() ([]models.Subscription, error) {
	return s.repo.List()
}

func (s *subscriptionService) Update(id uuid.UUID, input models.SubscriptionInput) error {
	return s.repo.Update(id, input)
}

func (s *subscriptionService) Delete(id uuid.UUID) error {
	return s.repo.Delete(id)
}

func (s *subscriptionService) GetTotalCost(userID, serviceName, startDateStr, endDateStr string) (int64, error) {
	return s.repo.GetTotalCost(userID, serviceName, startDateStr, endDateStr)
}
