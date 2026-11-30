package appeals

import (
	"context"
	"errors"

	"github.com/anatolyevichdan-glitch/tochka/backend/internal/identity"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("appeal not found")

type Store struct {
	Pool *pgxpool.Pool
}

type Created struct {
	Appeal         Appeal `json:"appeal"`
	TrackingNumber string `json:"trackingNumber"`
}

func (store Store) Create(ctx context.Context, input Input) (Created, error) {
	if err := input.Validate(); err != nil {
		return Created{}, err
	}
	id, err := identity.NewID()
	if err != nil {
		return Created{}, err
	}
	number, hash, err := identity.NewTrackingNumber()
	if err != nil {
		return Created{}, err
	}
	priority := "normal"
	if input.Category == "safety" {
		priority = "urgent"
	}
	appeal := Appeal{ID: id, Category: input.Category, Description: input.Description, Status: "new", Priority: priority}
	err = store.Pool.QueryRow(ctx, `INSERT INTO appeals
		(id, tracking_hash, category, description, priority) VALUES ($1, $2, $3, $4, $5)
		RETURNING created_at`, id, hash[:], input.Category, input.Description, priority).Scan(&appeal.CreatedAt)
	if err != nil {
		return Created{}, err
	}
	return Created{Appeal: appeal, TrackingNumber: number}, nil
}

func (store Store) ByTracking(ctx context.Context, number string) (Appeal, error) {
	hash, err := identity.HashTrackingNumber(number)
	if err != nil {
		return Appeal{}, ErrNotFound
	}
	var appeal Appeal
	err = store.Pool.QueryRow(ctx, `SELECT id, category, description, status, priority, created_at
		FROM appeals WHERE tracking_hash = $1`, hash[:]).Scan(
		&appeal.ID, &appeal.Category, &appeal.Description, &appeal.Status, &appeal.Priority, &appeal.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Appeal{}, ErrNotFound
	}
	return appeal, err
}
