package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/MohammedaminSa/FindIt/backend/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	// ErrClaimNotFound is returned when a requested claim record cannot be found.
	ErrClaimNotFound = errors.New("claim not found")
	// ErrDuplicateClaim is returned when a user already submitted a claim on the same item.
	ErrDuplicateClaim = errors.New("you have already submitted a claim for this item")
	// ErrNilClaim is returned when a nil claim pointer is provided.
	ErrNilClaim = errors.New("claim cannot be nil")
	// ErrClaimNotPending is returned when trying to review a claim that is not pending.
	ErrClaimNotPending = errors.New("claim is no longer pending")
)

type txBeginner interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

// ClaimRepository defines persistence operations for ownership claims.
type ClaimRepository interface {
	CreateClaim(ctx context.Context, claim *models.Claim) error
	GetClaimByID(ctx context.Context, id uuid.UUID) (*models.Claim, error)
	GetClaimsByItemID(ctx context.Context, itemID uuid.UUID) ([]models.Claim, error)
	GetClaimsByClaimantID(ctx context.Context, claimantID uuid.UUID) ([]models.Claim, error)
	HasExistingClaim(ctx context.Context, itemID, claimantID uuid.UUID) (bool, error)
	ApproveClaimTx(ctx context.Context, claimID, itemID uuid.UUID) (*models.Claim, []uuid.UUID, error)
	RejectClaim(ctx context.Context, claimID uuid.UUID) (*models.Claim, error)
}

// PostgresClaimRepository implements ClaimRepository using PostgreSQL.
type PostgresClaimRepository struct {
	db DBTX
}

// NewClaimRepository constructs a new PostgresClaimRepository.
func NewClaimRepository(db DBTX) *PostgresClaimRepository {
	return &PostgresClaimRepository{db: db}
}

// CreateClaim inserts a new ownership claim with PENDING status.
func (r *PostgresClaimRepository) CreateClaim(ctx context.Context, claim *models.Claim) error {
	if r.db == nil {
		return ErrNilDatabase
	}
	if claim == nil {
		return ErrNilClaim
	}

	if claim.Status == "" {
		claim.Status = models.ClaimStatusPending
	}

	query := `
		INSERT INTO claims (id, item_id, claimant_id, proof_description, status)
		VALUES (
			COALESCE(NULLIF($1, '00000000-0000-0000-0000-000000000000'::uuid), gen_random_uuid()),
			$2, $3, $4, $5
		)
		RETURNING id, status, created_at, updated_at
	`

	err := r.db.QueryRow(ctx, query,
		claim.ID,
		claim.ItemID,
		claim.ClaimantID,
		strings.TrimSpace(claim.ProofDescription),
		claim.Status,
	).Scan(&claim.ID, &claim.Status, &claim.CreatedAt, &claim.UpdatedAt)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" {
				return ErrDuplicateClaim
			}
			if pgErr.Code == "23503" {
				return ErrItemNotFound
			}
		}
		return fmt.Errorf("failed to create claim: %w", err)
	}

	return nil
}

// GetClaimByID retrieves a single claim by UUID, joined with claimant name and item title.
func (r *PostgresClaimRepository) GetClaimByID(ctx context.Context, id uuid.UUID) (*models.Claim, error) {
	if r.db == nil {
		return nil, ErrNilDatabase
	}
	if id == uuid.Nil {
		return nil, ErrClaimNotFound
	}

	query := `
		SELECT
			c.id, c.item_id, c.claimant_id, COALESCE(u.name, ''), COALESCE(i.title, ''),
			c.proof_description, c.status, c.created_at, c.updated_at
		FROM claims c
		LEFT JOIN users u ON u.id = c.claimant_id
		LEFT JOIN items i ON i.id = c.item_id
		WHERE c.id = $1
		LIMIT 1
	`

	claim, err := scanClaimRow(r.db.QueryRow(ctx, query, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrClaimNotFound
		}
		return nil, fmt.Errorf("failed to get claim by id: %w", err)
	}
	return claim, nil
}

// GetClaimsByItemID lists all claims submitted for a specific item.
func (r *PostgresClaimRepository) GetClaimsByItemID(ctx context.Context, itemID uuid.UUID) ([]models.Claim, error) {
	if r.db == nil {
		return nil, ErrNilDatabase
	}

	query := `
		SELECT
			c.id, c.item_id, c.claimant_id, COALESCE(u.name, ''), COALESCE(i.title, ''),
			c.proof_description, c.status, c.created_at, c.updated_at
		FROM claims c
		LEFT JOIN users u ON u.id = c.claimant_id
		LEFT JOIN items i ON i.id = c.item_id
		WHERE c.item_id = $1
		ORDER BY c.created_at DESC
	`

	return r.queryClaims(ctx, query, itemID)
}

// GetClaimsByClaimantID lists all claims submitted by a specific user.
func (r *PostgresClaimRepository) GetClaimsByClaimantID(ctx context.Context, claimantID uuid.UUID) ([]models.Claim, error) {
	if r.db == nil {
		return nil, ErrNilDatabase
	}

	query := `
		SELECT
			c.id, c.item_id, c.claimant_id, COALESCE(u.name, ''), COALESCE(i.title, ''),
			c.proof_description, c.status, c.created_at, c.updated_at
		FROM claims c
		LEFT JOIN users u ON u.id = c.claimant_id
		LEFT JOIN items i ON i.id = c.item_id
		WHERE c.claimant_id = $1
		ORDER BY c.created_at DESC
	`

	return r.queryClaims(ctx, query, claimantID)
}

// HasExistingClaim reports whether a claimant already submitted a claim for an item.
func (r *PostgresClaimRepository) HasExistingClaim(ctx context.Context, itemID, claimantID uuid.UUID) (bool, error) {
	if r.db == nil {
		return false, ErrNilDatabase
	}

	var exists bool
	err := r.db.QueryRow(
		ctx,
		`SELECT EXISTS(SELECT 1 FROM claims WHERE item_id = $1 AND claimant_id = $2)`,
		itemID,
		claimantID,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check existing claim: %w", err)
	}
	return exists, nil
}

// ApproveClaimTx atomically approves a pending claim, marks the item CLAIMED,
// and rejects all other pending claims on the same item.
func (r *PostgresClaimRepository) ApproveClaimTx(ctx context.Context, claimID, itemID uuid.UUID) (*models.Claim, []uuid.UUID, error) {
	if r.db == nil {
		return nil, nil, ErrNilDatabase
	}

	var executor DBTX = r.db
	var tx pgx.Tx
	if beginner, ok := r.db.(txBeginner); ok {
		var err error
		tx, err = beginner.Begin(ctx)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to begin claim approval transaction: %w", err)
		}
		defer func() {
			if tx != nil {
				_ = tx.Rollback(ctx)
			}
		}()
		executor = tx
	}

	// 1. Approve the selected pending claim
	approveQuery := `
		UPDATE claims
		SET status = 'APPROVED', updated_at = CURRENT_TIMESTAMP
		WHERE id = $1 AND item_id = $2 AND status = 'PENDING'
		RETURNING id
	`
	var approvedID uuid.UUID
	if err := executor.QueryRow(ctx, approveQuery, claimID, itemID).Scan(&approvedID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil, ErrClaimNotPending
		}
		return nil, nil, fmt.Errorf("failed to approve claim: %w", err)
	}

	// 2. Transition item status to CLAIMED
	if _, err := executor.Exec(ctx, `UPDATE items SET status = 'CLAIMED', updated_at = CURRENT_TIMESTAMP WHERE id = $1`, itemID); err != nil {
		return nil, nil, fmt.Errorf("failed to mark item as claimed: %w", err)
	}

	// 3. Reject all other pending claims for this item
	rejectOthersQuery := `
		UPDATE claims
		SET status = 'REJECTED', updated_at = CURRENT_TIMESTAMP
		WHERE item_id = $1 AND id <> $2 AND status = 'PENDING'
		RETURNING claimant_id
	`
	rows, err := executor.Query(ctx, rejectOthersQuery, itemID, claimID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to reject competing claims: %w", err)
	}

	rejectedClaimants := make([]uuid.UUID, 0)
	if rows != nil {
		defer rows.Close()
		for rows.Next() {
			var cid uuid.UUID
			if scanErr := rows.Scan(&cid); scanErr != nil {
				return nil, nil, fmt.Errorf("failed to scan rejected claimant id: %w", scanErr)
			}
			rejectedClaimants = append(rejectedClaimants, cid)
		}
		if rowsErr := rows.Err(); rowsErr != nil {
			return nil, nil, fmt.Errorf("rows error rejecting competing claims: %w", rowsErr)
		}
	}

	if tx != nil {
		if err := tx.Commit(ctx); err != nil {
			return nil, nil, fmt.Errorf("failed to commit claim approval transaction: %w", err)
		}
		tx = nil
	}

	approvedClaim, err := r.GetClaimByID(ctx, approvedID)
	if err != nil {
		return nil, nil, err
	}

	return approvedClaim, rejectedClaimants, nil
}

// RejectClaim transitions a single pending claim to REJECTED.
func (r *PostgresClaimRepository) RejectClaim(ctx context.Context, claimID uuid.UUID) (*models.Claim, error) {
	if r.db == nil {
		return nil, ErrNilDatabase
	}

	query := `
		UPDATE claims
		SET status = 'REJECTED', updated_at = CURRENT_TIMESTAMP
		WHERE id = $1 AND status = 'PENDING'
		RETURNING id
	`
	var updatedID uuid.UUID
	if err := r.db.QueryRow(ctx, query, claimID).Scan(&updatedID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrClaimNotPending
		}
		return nil, fmt.Errorf("failed to reject claim: %w", err)
	}

	return r.GetClaimByID(ctx, updatedID)
}

func (r *PostgresClaimRepository) queryClaims(ctx context.Context, query string, arg any) ([]models.Claim, error) {
	rows, err := r.db.Query(ctx, query, arg)
	if err != nil {
		return nil, fmt.Errorf("failed to query claims: %w", err)
	}
	defer rows.Close()

	claims := make([]models.Claim, 0)
	for rows.Next() {
		claim, err := scanClaimRow(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan claim row: %w", err)
		}
		claims = append(claims, *claim)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("claim rows iteration error: %w", err)
	}
	return claims, nil
}

func scanClaimRow(row pgx.Row) (*models.Claim, error) {
	claim := &models.Claim{}
	err := row.Scan(
		&claim.ID,
		&claim.ItemID,
		&claim.ClaimantID,
		&claim.ClaimantName,
		&claim.ItemTitle,
		&claim.ProofDescription,
		&claim.Status,
		&claim.CreatedAt,
		&claim.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return claim, nil
}
