package book

import (
	"context"
	"errors"

	sqlc "github.com/haniffaiq/go-crud-starter/internal/db/sqlc"
	"github.com/jackc/pgx/v5/pgtype"
)

type Service struct{ q *sqlc.Queries }

func NewService(q *sqlc.Queries) *Service { return &Service{q: q} }

var ErrNotFound = errors.New("book not found")

func (s *Service) Create(ctx context.Context, title, author string) (sqlc.Book, error) {
	return s.q.CreateBook(ctx, sqlc.CreateBookParams{Title: title, Author: author})
}

func (s *Service) Get(ctx context.Context, id pgtype.UUID) (sqlc.Book, error) {
	b, err := s.q.GetBook(ctx, id)
	if err != nil {
		return sqlc.Book{}, err
	}
	return b, nil
}

func (s *Service) List(ctx context.Context, limit, offset int32) ([]sqlc.Book, error) {
	return s.q.ListBooks(ctx, sqlc.ListBooksParams{Limit: limit, Offset: offset})
}

func (s *Service) Update(ctx context.Context, id pgtype.UUID, title, author string) (sqlc.Book, error) {
	return s.q.UpdateBook(ctx, sqlc.UpdateBookParams{ID: id, Title: title, Author: author})
}

func (s *Service) Delete(ctx context.Context, id pgtype.UUID) (pgtype.UUID, error) {
	return s.q.DeleteBook(ctx, id)
}
