package usecase_test

import (
	"testing"

	"github.com/durianpay/fullstack-boilerplate/internal/entity"
	"github.com/durianpay/fullstack-boilerplate/internal/module/payment/usecase"
)

type mockPaymentRepo struct {
	payments []entity.Payment
	err      error
}

func (m *mockPaymentRepo) ListPayments(id, status, sort *string) ([]entity.Payment, error) {
	return m.payments, m.err
}

func strPtr(s string) *string { return &s }

func TestListPayments_ReturnsAll(t *testing.T) {
	repo := &mockPaymentRepo{
		payments: []entity.Payment{
			{ID: 1, Merchant: "Tokopedia", Status: "completed", Amount: "150000"},
			{ID: 2, Merchant: "Shopee", Status: "processing", Amount: "75000"},
			{ID: 3, Merchant: "Lazada", Status: "failed", Amount: "200000"},
		},
	}
	uc := usecase.NewPaymentUsecase(repo)

	results, err := uc.ListPayments(nil, nil, nil)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(results) != 3 {
		t.Fatalf("expected 3 payments, got %d", len(results))
	}
}

func TestListPayments_FilterByStatus(t *testing.T) {
	repo := &mockPaymentRepo{
		payments: []entity.Payment{
			{ID: 1, Merchant: "Tokopedia", Status: "completed", Amount: "150000"},
		},
	}
	uc := usecase.NewPaymentUsecase(repo)

	results, err := uc.ListPayments(nil, strPtr("completed"), nil)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 payment, got %d", len(results))
	}
	if results[0].Status != "completed" {
		t.Fatalf("expected status completed, got %s", results[0].Status)
	}
}

func TestListPayments_RepoError(t *testing.T) {
	repo := &mockPaymentRepo{
		err: entity.ErrorInternal("db error"),
	}
	uc := usecase.NewPaymentUsecase(repo)

	_, err := uc.ListPayments(nil, nil, nil)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
