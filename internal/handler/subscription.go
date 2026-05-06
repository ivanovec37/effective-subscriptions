package handler

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"subscriptions/internal/model"
	"subscriptions/internal/repository"
	"subscriptions/internal/service"
)

type HTTPError struct {
    Error string `json:"error"`
}

type SubscriptionHandler struct {
    service *service.SubscriptionService
    logger  *zap.Logger
}

func NewSubscriptionHandler(service *service.SubscriptionService, logger *zap.Logger) *SubscriptionHandler {
    return &SubscriptionHandler{service: service, logger: logger}
}

// @Summary     Create subscription
// @Tags        Subscriptions
// @Accept      json
// @Produce     json
// @Param       request body model.CreateRequest true "Subscription data"
// @Success     201 {object} model.Subscription
// @Failure     400 {object} HTTPError
// @Failure     500 {object} HTTPError
// @Router       /api/v1/subscriptions [post]
func (h *SubscriptionHandler) Create(c *gin.Context) {
    var req model.CreateRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, HTTPError{Error: err.Error()})
        return
    }

    sub, err := h.service.Create(c.Request.Context(), req)
    if err != nil {
        h.logger.Error("create subscription failed", zap.Error(err))
        c.JSON(http.StatusInternalServerError, HTTPError{Error: "failed to create subscription"})
        return
    }

    c.JSON(http.StatusCreated, sub)
}

// @Summary     Get subscription by ID
// @Tags        Subscriptions
// @Produce     json
// @Param       id path string true "Subscription UUID"
// @Success     200 {object} model.Subscription
// @Failure     400 {object} HTTPError
// @Failure     404 {object} HTTPError
// @Router       /api/v1/subscriptions/{id} [get]
func (h *SubscriptionHandler) GetByID(c *gin.Context) {
    id, err := uuid.Parse(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, HTTPError{Error: "invalid id"})
        return
    }

    sub, err := h.service.GetByID(c.Request.Context(), id)
    if err != nil {
        h.logger.Error("get subscription failed", zap.Error(err))
        c.JSON(http.StatusNotFound, HTTPError{Error: "subscription not found"})
        return
    }

    c.JSON(http.StatusOK, sub)
}

// @Summary     Update subscription
// @Tags        Subscriptions
// @Accept      json
// @Produce     json
// @Param       id path string true "Subscription UUID"
// @Param       request body model.UpdateRequest true "Fields to update"
// @Success     200 {object} model.Subscription
// @Failure     400 {object} HTTPError
// @Failure     404 {object} HTTPError
// @Router       /api/v1/subscriptions/{id} [put]
func (h *SubscriptionHandler) Update(c *gin.Context) {
    id, err := uuid.Parse(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, HTTPError{Error: "invalid id"})
        return
    }

    var req model.UpdateRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, HTTPError{Error: err.Error()})
        return
    }

    sub, err := h.service.Update(c.Request.Context(), id, req)
    if err != nil {
        h.logger.Error("update subscription failed", zap.Error(err))
        c.JSON(http.StatusInternalServerError, HTTPError{Error: "failed to update subscription"})
        return
    }

    c.JSON(http.StatusOK, sub)
}

// @Summary     Delete subscription
// @Tags        Subscriptions
// @Param       id path string true "Subscription UUID"
// @Success     204
// @Failure     400 {object} HTTPError
// @Failure     404 {object} HTTPError
// @Router       /api/v1/subscriptions/{id} [delete]
func (h *SubscriptionHandler) Delete(c *gin.Context) {
    id, err := uuid.Parse(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, HTTPError{Error: "invalid id"})
        return
    }

    if err := h.service.Delete(c.Request.Context(), id); err != nil {
        h.logger.Error("delete subscription failed", zap.Error(err))
        c.JSON(http.StatusInternalServerError, HTTPError{Error: "failed to delete subscription"})
        return
    }

    c.Status(http.StatusNoContent)
}

// @Summary     List subscriptions with filters
// @Tags        Subscriptions
// @Produce     json
// @Param       user_id     query string false "User UUID"
// @Param       service_name query string false "Service name"
// @Param       limit       query int false "Limit" default(10)
// @Param       offset      query int false "Offset"
// @Success     200 {array} model.Subscription
// @Failure     400 {object} HTTPError
// @Router       /api/v1/subscriptions [get]
func (h *SubscriptionHandler) List(c *gin.Context) {
    filter := repository.ListFilter{
        Limit:  10,
        Offset: 0,
    }

    if uidStr := c.Query("user_id"); uidStr != "" {
        uid, err := uuid.Parse(uidStr)
        if err != nil {
            c.JSON(http.StatusBadRequest, HTTPError{Error: "invalid user_id"})
            return
        }
        filter.UserID = &uid
    }

    if sn := c.Query("service_name"); sn != "" {
        filter.ServiceName = &sn
    }

    if limit := c.Query("limit"); limit != "" {
        if v, err := parseInt(limit); err == nil && v > 0 {
            filter.Limit = v
        }
    }
    if offset := c.Query("offset"); offset != "" {
        if v, err := parseInt(offset); err == nil && v >= 0 {
            filter.Offset = v
        }
    }

    subs, err := h.service.List(c.Request.Context(), filter)
    if err != nil {
        h.logger.Error("list subscriptions failed", zap.Error(err))
        c.JSON(http.StatusInternalServerError, HTTPError{Error: "failed to list subscriptions"})
        return
    }

    c.JSON(http.StatusOK, subs)
}

func parseInt(s string) (int, error) {
    var val int
    _, err := fmt.Sscanf(s, "%d", &val)
    return val, err
}

// @Summary     Get total cost of subscriptions for a period
// @Tags        Subscriptions
// @Produce     json
// @Param       from         query string true  "Start month (MM-YYYY)"
// @Param       to           query string true  "End month (MM-YYYY)"
// @Param       user_id      query string false "Filter by user UUID"
// @Param       service_name query string false "Filter by service name"
// @Success     200 {object} model.CostResponse
// @Failure     400 {object} HTTPError
// @Router       /api/v1/subscriptions/cost [get]
func (h *SubscriptionHandler) GetCost(c *gin.Context) {
    from := c.Query("from")
    to := c.Query("to")
    if from == "" || to == "" {
        c.JSON(http.StatusBadRequest, HTTPError{Error: "from and to query params are required"})
        return
    }

    var userID *uuid.UUID
    if uidStr := c.Query("user_id"); uidStr != "" {
        uid, err := uuid.Parse(uidStr)
        if err != nil {
            c.JSON(http.StatusBadRequest, HTTPError{Error: "invalid user_id"})
            return
        }
        userID = &uid
    }

    var serviceName *string
    if sn := c.Query("service_name"); sn != "" {
        serviceName = &sn
    }

    total, err := h.service.TotalCost(c.Request.Context(), userID, serviceName, from, to)
    if err != nil {
        h.logger.Error("get cost failed", zap.Error(err))
        c.JSON(http.StatusBadRequest, HTTPError{Error: err.Error()})
        return
    }

    c.JSON(http.StatusOK, model.CostResponse{TotalCost: total})
}