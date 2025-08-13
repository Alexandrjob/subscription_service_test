package repositories

import (
	"database/sql"
	"fmt"
	"go-subscription-service/internal/models"
	"log"
	"time"

	"github.com/google/uuid"
)

type SubscriptionRepository interface {
	Create(subscription models.Subscription) (models.Subscription, error)
	GetByID(id uuid.UUID) (models.Subscription, error)
	List() ([]models.Subscription, error)
	Update(id uuid.UUID, input models.SubscriptionInput) error
	Delete(id uuid.UUID) error
	GetTotalCost(userID, serviceName, startDateStr, endDateStr string) (int64, error)
}

type subscriptionRepository struct {
	db *sql.DB
}

func NewSubscriptionRepository(db *sql.DB) SubscriptionRepository {
	return &subscriptionRepository{db: db}
}

func (r *subscriptionRepository) Create(subscription models.Subscription) (models.Subscription, error) {
	query := `INSERT INTO subscriptions (id, service_name, price, user_id, start_date, end_date) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`
	err := r.db.QueryRow(query, subscription.ID, subscription.ServiceName, subscription.Price, subscription.UserID, subscription.StartDate, subscription.EndDate).Scan(&subscription.ID)
	if err != nil {
		log.Printf("Error inserting subscription: %v", err)
		return models.Subscription{}, fmt.Errorf("failed to create subscription")
	}
	return subscription, nil
}

func (r *subscriptionRepository) GetByID(id uuid.UUID) (models.Subscription, error) {
	var subscription models.Subscription
	var endDate sql.NullTime

	query := `SELECT id, service_name, price, user_id, start_date, end_date FROM subscriptions WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(
		&subscription.ID,
		&subscription.ServiceName,
		&subscription.Price,
		&subscription.UserID,
		&subscription.StartDate,
		&endDate,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return models.Subscription{}, fmt.Errorf("subscription not found")
		}
		return models.Subscription{}, fmt.Errorf("failed to get subscription")
	}

	if endDate.Valid {
		subscription.EndDate = &endDate.Time
	} else {
		subscription.EndDate = nil
	}

	return subscription, nil
}

func (r *subscriptionRepository) List() ([]models.Subscription, error) {
	var subscriptions []models.Subscription

	query := `SELECT id, service_name, price, user_id, start_date, end_date FROM subscriptions`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to list subscriptions")
	}
	defer rows.Close()

	for rows.Next() {
		var subscription models.Subscription
		var endDate sql.NullTime
		err := rows.Scan(
			&subscription.ID,
			&subscription.ServiceName,
			&subscription.Price,
			&subscription.UserID,
			&subscription.StartDate,
			&endDate,
		)
		if err != nil {
			log.Printf("Error scanning subscription row: %v", err)
			continue
		}
		if endDate.Valid {
			subscription.EndDate = &endDate.Time
		} else {
			subscription.EndDate = nil
		}
		subscriptions = append(subscriptions, subscription)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to list subscriptions")
	}

	return subscriptions, nil
}

func (r *subscriptionRepository) Update(id uuid.UUID, input models.SubscriptionInput) error {
	startDate, err := time.Parse("2006-01", input.StartDate)
	if err != nil {
		return fmt.Errorf("invalid start_date format. Expected YYYY-MM.")
	}

	var endDate sql.NullTime
	if input.EndDate != nil && *input.EndDate != "" {
		parsedEndDate, err := time.Parse("2006-01", *input.EndDate)
		if err != nil {
			return fmt.Errorf("invalid end_date format. Expected YYYY-MM.")
		}
		endDate = sql.NullTime{Time: parsedEndDate, Valid: true}
	} else {
		endDate = sql.NullTime{Valid: false}
	}

	query := `UPDATE subscriptions SET service_name = $1, price = $2, user_id = $3, start_date = $4, end_date = $5 WHERE id = $6 RETURNING id`
	result, err := r.db.Exec(query, input.ServiceName, input.Price, input.UserID, startDate, endDate, id)
	if err != nil {
		return fmt.Errorf("failed to update subscription")
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("subscription not found")
	}

	return nil
}

func (r *subscriptionRepository) Delete(id uuid.UUID) error {
	query := `DELETE FROM subscriptions WHERE id = $1`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete subscription")
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("subscription not found")
	}

	return nil
}

func (r *subscriptionRepository) GetTotalCost(userID, serviceName, startDateStr, endDateStr string) (int64, error) {
	var args []interface{}
	query := `SELECT SUM(price) FROM subscriptions WHERE 1=1`
	argCount := 1

	if userID != "" {
		_, err := uuid.Parse(userID)
		if err != nil {
			return 0, fmt.Errorf("invalid user_id format")
		}
		query += fmt.Sprintf(" AND user_id = $%d", argCount)
		args = append(args, userID)
		argCount++
	}
	if serviceName != "" {
		query += fmt.Sprintf(" AND service_name ILIKE $%d", argCount)
		args = append(args, "%"+serviceName+"%")
		argCount++
	}
	if startDateStr != "" {
		startDate, err := time.Parse("2006-01", startDateStr)
		if err != nil {
			return 0, fmt.Errorf("invalid start_date format. Expected YYYY-MM.")
		}
		query += fmt.Sprintf(" AND start_date >= $%d", argCount)
		args = append(args, startDate)
		argCount++
	}
	if endDateStr != "" {
		endDate, err := time.Parse("2006-01", endDateStr)
		if err != nil {
			return 0, fmt.Errorf("invalid end_date format. Expected YYYY-MM.")
		}
		query += fmt.Sprintf(" AND (end_date IS NULL OR end_date <= $%d)", argCount)
		args = append(args, endDate)
		argCount++
	}

	var totalCost sql.NullInt64
	err := r.db.QueryRow(query, args...).Scan(&totalCost)
	if err != nil {
		return 0, fmt.Errorf("failed to calculate total subscription cost")
	}

	if totalCost.Valid {
		return totalCost.Int64, nil
	}

	return 0, nil
}
