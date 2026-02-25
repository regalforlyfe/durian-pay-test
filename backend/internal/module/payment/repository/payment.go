package repository

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/durianpay/fullstack-boilerplate/internal/entity"
)

type PaymentRepository interface {
	ListPayments(id, status, sort *string) ([]entity.Payment, error)
}

type Payment struct {
	db *sql.DB
}

func NewPaymentRepo(db *sql.DB) *Payment {
	return &Payment{db: db}
}

var allowedSortFields = map[string]string{
	"created_at": "created_at",
	"amount":     "amount",
	"status":     "status",
}

func buildOrderClause(sort string) string {
	var parts []string
	for _, field := range strings.Split(sort, ",") {
		field = strings.TrimSpace(field)
		if field == "" {
			continue
		}
		dir := "ASC"
		if strings.HasPrefix(field, "-") {
			dir = "DESC"
			field = field[1:]
		}
		if col, ok := allowedSortFields[field]; ok {
			parts = append(parts, fmt.Sprintf("%s %s", col, dir))
		}
	}
	return strings.Join(parts, ", ")
}

func (r *Payment) ListPayments(id, status, sort *string) ([]entity.Payment, error) {
	query := "SELECT id, merchant, status, amount, created_at FROM payments WHERE 1=1"
	var args []interface{}

	if id != nil && *id != "" {
		query += " AND id = ?"
		args = append(args, *id)
	}
	if status != nil && *status != "" {
		query += " AND status = ?"
		args = append(args, *status)
	}
	if sort != nil && *sort != "" {
		if order := buildOrderClause(*sort); order != "" {
			query += " ORDER BY " + order
		}
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, entity.WrapError(err, entity.ErrorCodeInternal, "db error")
	}
	defer rows.Close()

	payments := []entity.Payment{}
	for rows.Next() {
		var p entity.Payment
		if err := rows.Scan(&p.ID, &p.Merchant, &p.Status, &p.Amount, &p.CreatedAt); err != nil {
			return nil, entity.WrapError(err, entity.ErrorCodeInternal, "scan error")
		}
		payments = append(payments, p)
	}
	return payments, nil
}
