// Работа с таблицей appeals: создание обращения и поиск по трек-номеру.
package appeals

import (
	"context"
	"errors"
	"github.com/anatolyevichdan-glitch/tochka/backend/internal/classifier"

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
	// Исходный номер отдаём заявителю, а хеш сохраняем в базе.
	number, hash, err := identity.NewTrackingNumber()
	if err != nil {
		return Created{}, err
	}
	// Определяем приоритет по категории и кризисным фразам.
	priority := "normal"
	if input.Category == "safety" || classifier.Crisis(input.Description) {
		priority = "urgent"
	}
	appeal := Appeal{ID: id, Category: input.Category, Description: input.Description, Status: "new", Priority: priority}
	var preferred *string
	if input.PreviousTracking != "" {
		previous, err := identity.HashTrackingNumber(input.PreviousTracking)
		if err != nil {
			return Created{}, ErrInvalid
		}
		var employeeID string
		err = store.Pool.QueryRow(ctx, `SELECT e.id FROM appeals a JOIN employees e ON e.id=a.expert_id WHERE a.tracking_hash=$1 AND e.active AND e.role IN ('psychologist','lawyer','conflictologist')`, previous[:]).Scan(&employeeID)
		if err != nil {
			return Created{}, ErrInvalid
		}
		preferred = &employeeID
	}
	// Параметризованный INSERT сохраняет обращение и возвращает дату создания.
	err = store.Pool.QueryRow(ctx, `INSERT INTO appeals
		(id, tracking_hash, category, description, priority, suggested_category, crisis_hint, preferred_expert_id) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING created_at`, id, hash[:], input.Category, input.Description, priority, classifier.Category(input.Description), classifier.Crisis(input.Description), preferred).Scan(&appeal.CreatedAt)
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
	// Ищем запись по хешу номера.
	err = store.Pool.QueryRow(ctx, `SELECT id, category, description, status, priority, created_at
		FROM appeals WHERE tracking_hash = $1`, hash[:]).Scan(
		&appeal.ID, &appeal.Category, &appeal.Description, &appeal.Status, &appeal.Priority, &appeal.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Appeal{}, ErrNotFound
	}
	return appeal, err
}
