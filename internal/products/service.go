package products

import (
	"context"

	// "repo" is an import alias (nickname) for the sqlc-generated database package.
	repo "github.com/bikipramanik/ecom-api/internal/adapters/postgresql/sqlc"
)

// Service defines what product operations our business logic supports (like an abstract class in Dart).
type Service interface {
	ListProducts(ctx context.Context) ([]repo.Product, error)
	FindProductById(ctx context.Context, id int64) (repo.Product, error)
}

// svc is the concrete implementation of Service.
// It depends on repo.Querier (an interface) rather than a concrete DB so it is easy to test.
type svc struct {
	repo repo.Querier
}

// NewService creates a product Service with its database repository injected.
func NewService(repo repo.Querier) Service {
	return &svc{repo: repo}
}

// ListProducts fetches all products from the repository.
func (s *svc) ListProducts(ctx context.Context) ([]repo.Product, error) {
	return s.repo.ListProducts(ctx)
}

// FindProductById fetches one product by ID from the repository.
func (s *svc) FindProductById(ctx context.Context, id int64) (repo.Product, error) {
	return s.repo.FindProductById(ctx, id)
}
