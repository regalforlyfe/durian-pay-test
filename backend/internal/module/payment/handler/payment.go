package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/durianpay/fullstack-boilerplate/internal/config"
	"github.com/durianpay/fullstack-boilerplate/internal/entity"
	paymentUsecase "github.com/durianpay/fullstack-boilerplate/internal/module/payment/usecase"
	"github.com/durianpay/fullstack-boilerplate/internal/openapigen"
	"github.com/durianpay/fullstack-boilerplate/internal/transport"
	"github.com/golang-jwt/jwt/v5"
)

type PaymentHandler struct {
	paymentUC paymentUsecase.PaymentUsecase
}

func NewPaymentHandler(paymentUC paymentUsecase.PaymentUsecase) *PaymentHandler {
	return &PaymentHandler{paymentUC: paymentUC}
}

func (h *PaymentHandler) GetDashboardV1Payments(w http.ResponseWriter, r *http.Request, params openapigen.GetDashboardV1PaymentsParams) {
	if err := validateJWT(r); err != nil {
		transport.WriteAppError(w, err)
		return
	}

	payments, err := h.paymentUC.ListPayments(params.Id, params.Status, params.Sort)
	if err != nil {
		transport.WriteError(w, err)
		return
	}

	var result []openapigen.Payment
	for _, p := range payments {
		id := fmt.Sprintf("%d", p.ID)
		createdAt := p.CreatedAt
		result = append(result, openapigen.Payment{
			Id:        &id,
			Merchant:  &p.Merchant,
			Status:    &p.Status,
			Amount:    &p.Amount,
			CreatedAt: &createdAt,
		})
	}

	if result == nil {
		result = []openapigen.Payment{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(openapigen.PaymentListResponse{Payments: &result})
}

func validateJWT(r *http.Request) *entity.AppError {
	authHeader := r.Header.Get("Authorization")
	if !strings.HasPrefix(authHeader, "Bearer ") {
		return entity.ErrorUnauthorized("missing or invalid token")
	}
	tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return config.JwtSecret, nil
	})
	if err != nil || !token.Valid {
		return entity.ErrorUnauthorized("invalid token")
	}
	return nil
}
