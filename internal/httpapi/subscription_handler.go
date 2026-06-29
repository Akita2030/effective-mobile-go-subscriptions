package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"subscriptions/internal/domain"
	"subscriptions/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type SubscriptionHandler struct {
	logger  *slog.Logger
	service *service.SubscriptionService
}

type subscriptionRequest struct {
	ServiceName string  `json:"service_name"`
	Price       int     `json:"price"`
	UserID      string  `json:"user_id"`
	StartDate   string  `json:"start_date"`
	EndDate     *string `json:"end_date,omitempty"`
}

type subscriptionResponse struct {
	ID          string  `json:"id"`
	ServiceName string  `json:"service_name"`
	Price       int     `json:"price"`
	UserID      string  `json:"user_id"`
	StartDate   string  `json:"start_date"`
	EndDate     *string `json:"end_date,omitempty"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
}

type listSubscriptionsResponse struct {
	Items []subscriptionResponse `json:"items"`
}

func NewSubscriptionHandler(logger *slog.Logger, service *service.SubscriptionService) *SubscriptionHandler {
	return &SubscriptionHandler{
		logger:  logger,
		service: service,
	}
}

func (h *SubscriptionHandler) Create(writer http.ResponseWriter, request *http.Request) {
	var body subscriptionRequest
	if err := decodeRequestBody(request, &body); err != nil {
		writeError(writer, http.StatusBadRequest, "invalid request body")
		return
	}

	input, err := toCreateInput(body)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err.Error())
		return
	}

	subscription, err := h.service.Create(request.Context(), input)
	if err != nil {
		h.handleDomainError(writer, err)
		return
	}

	writeJSON(writer, http.StatusCreated, toSubscriptionResponse(subscription))
}

func (h *SubscriptionHandler) GetByID(writer http.ResponseWriter, request *http.Request) {
	id, err := parseUUIDParam(request, "id")
	if err != nil {
		writeError(writer, http.StatusBadRequest, err.Error())
		return
	}

	subscription, err := h.service.GetByID(request.Context(), id)
	if err != nil {
		h.handleDomainError(writer, err)
		return
	}

	writeJSON(writer, http.StatusOK, toSubscriptionResponse(subscription))
}

func (h *SubscriptionHandler) List(writer http.ResponseWriter, request *http.Request) {
	page, err := parsePositiveInt(request.URL.Query().Get("page"), 1)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err.Error())
		return
	}

	limit, err := parsePositiveInt(request.URL.Query().Get("limit"), 10)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err.Error())
		return
	}

	userID, err := parseOptionalUUID(request.URL.Query().Get("user_id"))
	if err != nil {
		writeError(writer, http.StatusBadRequest, err.Error())
		return
	}

	subscriptions, err := h.service.List(request.Context(), service.ListSubscriptionsInput{
		Page:        page,
		Limit:       limit,
		UserID:      userID,
		ServiceName: strings.TrimSpace(request.URL.Query().Get("service_name")),
	})
	if err != nil {
		h.logger.Error("failed to list subscriptions", slog.Any("error", err))
		writeError(writer, http.StatusInternalServerError, "internal server error")
		return
	}

	items := make([]subscriptionResponse, 0, len(subscriptions))
	for _, subscription := range subscriptions {
		items = append(items, toSubscriptionResponse(subscription))
	}

	writeJSON(writer, http.StatusOK, listSubscriptionsResponse{Items: items})
}

func (h *SubscriptionHandler) Update(writer http.ResponseWriter, request *http.Request) {
	id, err := parseUUIDParam(request, "id")
	if err != nil {
		writeError(writer, http.StatusBadRequest, err.Error())
		return
	}

	var body subscriptionRequest
	if err := decodeRequestBody(request, &body); err != nil {
		writeError(writer, http.StatusBadRequest, "invalid request body")
		return
	}

	input, err := toUpdateInput(body)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err.Error())
		return
	}

	subscription, err := h.service.Update(request.Context(), id, input)
	if err != nil {
		h.handleDomainError(writer, err)
		return
	}

	writeJSON(writer, http.StatusOK, toSubscriptionResponse(subscription))
}

func (h *SubscriptionHandler) Delete(writer http.ResponseWriter, request *http.Request) {
	id, err := parseUUIDParam(request, "id")
	if err != nil {
		writeError(writer, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.service.Delete(request.Context(), id); err != nil {
		h.handleDomainError(writer, err)
		return
	}

	writer.WriteHeader(http.StatusNoContent)
}

func (h *SubscriptionHandler) CalculateTotalCost(writer http.ResponseWriter, request *http.Request) {
	userID, err := parseOptionalUUID(request.URL.Query().Get("user_id"))
	if err != nil {
		writeError(writer, http.StatusBadRequest, err.Error())
		return
	}

	input := service.CalculateTotalCostInput{
		UserID:      userID,
		ServiceName: strings.TrimSpace(request.URL.Query().Get("service_name")),
		From:        request.URL.Query().Get("from"),
		To:          request.URL.Query().Get("to"),
	}

	if strings.TrimSpace(input.From) == "" || strings.TrimSpace(input.To) == "" {
		writeError(writer, http.StatusBadRequest, "from and to query params are required")
		return
	}

	summary, err := h.service.CalculateTotalCost(request.Context(), input)
	if err != nil {
		h.handleDomainError(writer, err)
		return
	}

	writeJSON(writer, http.StatusOK, summary)
}

func (h *SubscriptionHandler) handleDomainError(writer http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrSubscriptionNotFound):
		writeError(writer, http.StatusNotFound, err.Error())
	case errors.Is(err, domain.ErrInvalidPeriod), errors.Is(err, domain.ErrInvalidDates):
		writeError(writer, http.StatusBadRequest, err.Error())
	default:
		if strings.Contains(err.Error(), "date must match MM-YYYY format") {
			writeError(writer, http.StatusBadRequest, err.Error())
			return
		}

		h.logger.Error("request failed", slog.Any("error", err))
		writeError(writer, http.StatusInternalServerError, "internal server error")
	}
}

func toCreateInput(body subscriptionRequest) (service.CreateSubscriptionInput, error) {
	userID, err := validateSubscriptionRequest(body)
	if err != nil {
		return service.CreateSubscriptionInput{}, err
	}

	return service.CreateSubscriptionInput{
		ServiceName: strings.TrimSpace(body.ServiceName),
		Price:       body.Price,
		UserID:      userID,
		StartDate:   strings.TrimSpace(body.StartDate),
		EndDate:     body.EndDate,
	}, nil
}

func toUpdateInput(body subscriptionRequest) (service.UpdateSubscriptionInput, error) {
	userID, err := validateSubscriptionRequest(body)
	if err != nil {
		return service.UpdateSubscriptionInput{}, err
	}

	return service.UpdateSubscriptionInput{
		ServiceName: strings.TrimSpace(body.ServiceName),
		Price:       body.Price,
		UserID:      userID,
		StartDate:   strings.TrimSpace(body.StartDate),
		EndDate:     body.EndDate,
	}, nil
}

func validateSubscriptionRequest(body subscriptionRequest) (uuid.UUID, error) {
	if strings.TrimSpace(body.ServiceName) == "" {
		return uuid.Nil, errors.New("service_name is required")
	}

	if body.Price < 0 {
		return uuid.Nil, errors.New("price must be greater than or equal to 0")
	}

	if strings.TrimSpace(body.StartDate) == "" {
		return uuid.Nil, errors.New("start_date is required")
	}

	userID, err := uuid.Parse(strings.TrimSpace(body.UserID))
	if err != nil {
		return uuid.Nil, errors.New("user_id must be a valid UUID")
	}

	return userID, nil
}

func toSubscriptionResponse(subscription domain.Subscription) subscriptionResponse {
	var endDate *string
	if subscription.EndDate != nil {
		formatted := service.FormatMonthYear(*subscription.EndDate)
		endDate = &formatted
	}

	return subscriptionResponse{
		ID:          subscription.ID.String(),
		ServiceName: subscription.ServiceName,
		Price:       subscription.Price,
		UserID:      subscription.UserID.String(),
		StartDate:   service.FormatMonthYear(subscription.StartDate),
		EndDate:     endDate,
		CreatedAt:   subscription.CreatedAt.UTC().Format(timeLayout),
		UpdatedAt:   subscription.UpdatedAt.UTC().Format(timeLayout),
	}
}

const timeLayout = "2006-01-02T15:04:05Z07:00"

func parseUUIDParam(request *http.Request, name string) (uuid.UUID, error) {
	value := chi.URLParam(request, name)
	id, err := uuid.Parse(value)
	if err != nil {
		return uuid.Nil, errors.New(name + " must be a valid UUID")
	}

	return id, nil
}

func parseOptionalUUID(value string) (*uuid.UUID, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil, nil
	}

	id, err := uuid.Parse(trimmed)
	if err != nil {
		return nil, errors.New("user_id must be a valid UUID")
	}

	return &id, nil
}

func parsePositiveInt(value string, fallback int) (int, error) {
	if strings.TrimSpace(value) == "" {
		return fallback, nil
	}

	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		return 0, errors.New("page and limit must be positive integers")
	}

	return parsed, nil
}

func decodeRequestBody(request *http.Request, destination any) error {
	decoder := json.NewDecoder(request.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(destination); err != nil {
		return err
	}

	var extra json.RawMessage
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return errors.New("request body must contain a single JSON object")
		}

		return err
	}

	return nil
}
