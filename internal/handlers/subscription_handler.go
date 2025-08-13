package handlers

import (
	"go-subscription-service/internal/models"
	"go-subscription-service/internal/services"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type SubscriptionHandler struct {
	service services.SubscriptionService
}

func NewSubscriptionHandler(service services.SubscriptionService) *SubscriptionHandler {
	return &SubscriptionHandler{service: service}
}

// @Summary Create a new subscription
// @Description Create a new user subscription with the provided details
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param subscription body models.SubscriptionInput true "Subscription object to be created"
// @Success 201 {object} models.Subscription
// @Failure 400 {object} map[string]string "Error message"
// @Failure 500 {object} map[string]string "Error message"
// @Router /subscriptions [post]
func (h *SubscriptionHandler) CreateSubscription(c *gin.Context) {
	var input models.SubscriptionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		log.Printf("Error binding JSON for createSubscription: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	startDate, err := time.Parse("2006-01", input.StartDate)
	if err != nil {
		log.Printf("Error parsing start_date: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid start_date format. Expected YYYY-MM."})
		return
	}

	var endDate *time.Time
	if input.EndDate != nil && *input.EndDate != "" {
		parsedEndDate, err := time.Parse("2006-01", *input.EndDate)
		if err != nil {
			log.Printf("Error parsing end_date: %v", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid end_date format. Expected YYYY-MM."})
			return
		}
		endDate = &parsedEndDate
	}

	subscription := models.Subscription{
		ID:          uuid.New(),
		ServiceName: input.ServiceName,
		Price:       input.Price,
		UserID:      input.UserID,
		StartDate:   startDate,
		EndDate:     endDate,
	}

	newSubscription, err := h.service.Create(subscription)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	log.Printf("Subscription created: %s", newSubscription.ID.String())
	c.JSON(http.StatusCreated, newSubscription)
}

// @Summary Get a subscription by ID
// @Description Retrieve a single subscription by its UUID
// @Tags subscriptions
// @Produce json
// @Param id path string true "Subscription ID"
// @Success 200 {object} models.Subscription
// @Failure 400 {object} map[string]string "Error message"
// @Failure 404 {object} map[string]string "Error message"
// @Failure 500 {object} map[string]string "Error message"
// @Router /subscriptions/{id} [get]
func (h *SubscriptionHandler) GetSubscription(c *gin.Context) {
	id := c.Param("id")

	subscriptionID, err := uuid.Parse(id)
	if err != nil {
		log.Printf("Error parsing subscription ID: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid subscription ID"})
		return
	}

	subscription, err := h.service.GetByID(subscriptionID)
	if err != nil {
		if err.Error() == "subscription not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	log.Printf("Subscription retrieved: %s", subscription.ID.String())
	c.JSON(http.StatusOK, subscription)
}

// @Summary List all subscriptions
// @Description Retrieve a list of all user subscriptions
// @Tags subscriptions
// @Produce json
// @Success 200 {array} models.Subscription
// @Failure 500 {object} map[string]string "Error message"
// @Router /subscriptions [get]
func (h *SubscriptionHandler) ListSubscriptions(c *gin.Context) {
	subscriptions, err := h.service.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	log.Println("Subscriptions listed successfully")
	c.JSON(http.StatusOK, subscriptions)
}

// @Summary Update a subscription
// @Description Update an existing user subscription by its ID
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "Subscription ID"
// @Param subscription body models.SubscriptionInput true "Updated subscription object"
// @Success 200 {object} map[string]string "Success message"
// @Failure 400 {object} map[string]string "Error message"
// @Failure 404 {object} map[string]string "Error message"
// @Failure 500 {object} map[string]string "Error message"
// @Router /subscriptions/{id} [put]
func (h *SubscriptionHandler) UpdateSubscription(c *gin.Context) {
	id := c.Param("id")

	subscriptionID, err := uuid.Parse(id)
	if err != nil {
		log.Printf("Error parsing subscription ID for update: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid subscription ID"})
		return
	}

	var input models.SubscriptionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		log.Printf("Error binding JSON for updateSubscription: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = h.service.Update(subscriptionID, input)
	if err != nil {
		if err.Error() == "subscription not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	log.Printf("Subscription updated: %s", subscriptionID.String())
	c.JSON(http.StatusOK, gin.H{"message": "Subscription updated successfully"})
}

// @Summary Delete a subscription
// @Description Delete a user subscription by its ID
// @Tags subscriptions
// @Produce json
// @Param id path string true "Subscription ID"
// @Success 200 {object} map[string]string "Success message"
// @Failure 400 {object} map[string]string "Error message"
// @Failure 404 {object} map[string]string "Error message"
// @Failure 500 {object} map[string]string "Error message"
// @Router /subscriptions/{id} [delete]
func (h *SubscriptionHandler) DeleteSubscription(c *gin.Context) {
	id := c.Param("id")

	subscriptionID, err := uuid.Parse(id)
	if err != nil {
		log.Printf("Error parsing subscription ID for delete: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid subscription ID"})
		return
	}

	err = h.service.Delete(subscriptionID)
	if err != nil {
		if err.Error() == "subscription not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	log.Printf("Subscription deleted: %s", subscriptionID.String())
	c.JSON(http.StatusOK, gin.H{"message": "Subscription deleted successfully"})
}

// @Summary Get total subscription cost
// @Description Calculate the total cost of subscriptions based on filters
// @Tags subscriptions
// @Produce json
// @Param user_id query string false "Filter by User ID"
// @Param service_name query string false "Filter by Service Name (case-insensitive partial match)"
// @Param start_date query string false "Filter by Start Date (YYYY-MM)"
// @Param end_date query string false "Filter by End Date (YYYY-MM)"
// @Success 200 {object} map[string]int "Total cost"
// @Failure 400 {object} map[string]string "Error message"
// @Failure 500 {object} map[string]string "Error message"
// @Router /subscriptions/total [get]
func (h *SubscriptionHandler) GetTotalSubscriptionCost(c *gin.Context) {
	userID := c.Query("user_id")
	serviceName := c.Query("service_name")
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	totalCost, err := h.service.GetTotalCost(userID, serviceName, startDateStr, endDateStr)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	log.Printf("Total subscription cost calculated: %d", totalCost)
	c.JSON(http.StatusOK, gin.H{"total_cost": totalCost})
}
