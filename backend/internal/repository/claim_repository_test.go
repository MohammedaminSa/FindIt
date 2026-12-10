package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/MohammedaminSa/FindIt/backend/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestPostgresClaimRepository_CreateClaim(t *testing.T) {
	ctx := context.Background()
	now := time.Now().UTC()
	claimID := uuid.New()

	t.Run("success", func(t *testing.T) {
		mockDB := &mockDBTX{
			queryRowFunc: func(ctx context.Context, sql string, args ...any) pgx.Row {
				return &mockRow{
					scanFunc: func(dest ...any) error {
						*dest[0].(*uuid.UUID) = claimID
						*dest[1].(*models.ClaimStatus) = models.ClaimStatusPending
						*dest[2].(*time.Time) = now
						*dest[3].(*time.Time) = now
						return nil
					},
				}
			},
		}

		repo := NewClaimRepository(mockDB)
		c := &models.Claim{
			ItemID:           uuid.New(),
			ClaimantID:       uuid.New(),
			ProofDescription: "Has my initials engraved on the back",
		}

		if err := repo.CreateClaim(ctx, c); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if c.ID != claimID || c.Status != models.ClaimStatusPending {
			t.Errorf("unexpected claim state: %+v", c)
		}
	})

	t.Run("duplicate claim returns ErrDuplicateClaim", func(t *testing.T) {
		mockDB := &mockDBTX{
			queryRowFunc: func(ctx context.Context, sql string, args ...any) pgx.Row {
				return &mockRow{
					scanFunc: func(dest ...any) error {
						return &pgconn.PgError{Code: "23505"}
					},
				}
			},
		}

		repo := NewClaimRepository(mockDB)
		err := repo.CreateClaim(ctx, &models.Claim{
			ItemID:           uuid.New(),
			ClaimantID:       uuid.New(),
			ProofDescription: "Duplicate attempt",
		})
		if !errors.Is(err, ErrDuplicateClaim) {
			t.Errorf("expected ErrDuplicateClaim, got %v", err)
		}
	})

	t.Run("reject claim not pending", func(t *testing.T) {
		mockDB := &mockDBTX{
			queryRowFunc: func(ctx context.Context, sql string, args ...any) pgx.Row {
				return &mockRow{
					scanFunc: func(dest ...any) error {
						return pgx.ErrNoRows
					},
				}
			},
		}
		repo := NewClaimRepository(mockDB)
		_, err := repo.RejectClaim(ctx, claimID)
		if !errors.Is(err, ErrClaimNotPending) {
			t.Errorf("expected ErrClaimNotPending, got %v", err)
		}
	})
}
