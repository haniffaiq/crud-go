package transaction

import (
	"context"

	sqlc "github.com/haniffaiq/go-crud-starter/internal/db/sqlc"
	"github.com/jackc/pgx/v5/pgtype"
)

type Service struct{ q *sqlc.Queries }

func NewService(q *sqlc.Queries) *Service { return &Service{q: q} }

func (s *Service) Create(ctx context.Context, date pgtype.Timestamptz, desc, category, typ string, amount int64, attachments []string, createdBy string) (sqlc.Transaction, error) {
	return s.q.CreateTransaction(ctx, sqlc.CreateTransactionParams{
		Date:        date,
		Description: desc,
		Category:    category,
		Type:        typ,
		Amount:      amount,
		Attachments: attachments,
		CreatedBy:   createdBy,
	})
}

func (s *Service) Get(ctx context.Context, id pgtype.UUID) (sqlc.Transaction, error) {
	return s.q.GetTransaction(ctx, id)
}

func (s *Service) List(ctx context.Context, from, to *pgtype.Timestamptz, category, typ *string, limit, offset int32) ([]sqlc.Transaction, error) {
	// Null handling untuk filter opsional
	var f, t pgtype.Timestamptz
	if from != nil {
		f = *from
	}
	if to != nil {
		t = *to
	}

	var c, ty pgtype.Text
	if category != nil {
		c = pgtype.Text{String: *category, Valid: true}
	}
	if typ != nil {
		ty = pgtype.Text{String: *typ, Valid: true}
	}

	return s.q.ListTransactions(ctx,
		sqlc.ListTransactionsParams{
			Column1: f,         // from
			Column2: t,         // to
			Column3: c.String,  // category (nullable by WHERE)
			Column4: ty.String, // type (nullable)
			Limit:   limit,
			Offset:  offset,
		},
	)
}

func (s *Service) Update(ctx context.Context, id pgtype.UUID, date pgtype.Timestamptz, desc, category, typ string, amount int64, attachments []string) (sqlc.Transaction, error) {
	return s.q.UpdateTransaction(ctx, sqlc.UpdateTransactionParams{
		ID:          id,
		Date:        date,
		Description: desc,
		Category:    category,
		Type:        typ,
		Amount:      amount,
		Attachments: attachments,
	})
}

func (s *Service) Delete(ctx context.Context, id pgtype.UUID) (sqlc.Transaction, error) {
	return s.q.DeleteTransaction(ctx, id)
}
