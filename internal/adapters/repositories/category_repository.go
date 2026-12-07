package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/LoResuelvo/loresuelvo-api/internal/domain/category"
	"github.com/jackc/pgx/v5/pgconn"
)

const categoryNormalizedNameUniqueConstraint = "categories_normalized_name_unique"

const categoryColumns = `id, name, normalized_name, enabled, version, icon, description`

type categoryRowScanner interface {
	Scan(dest ...any) error
}

func scanCategory(row categoryRowScanner, target *category.Category) error {
	return row.Scan(&target.ID, &target.Name, &target.NormalizedName, &target.Enabled, &target.Version, &target.Icon, &target.Description)
}

type CategoryRepository struct {
	db *sql.DB
}

func NewCategoryRepository(db *sql.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

func (repository *CategoryRepository) Save(categoryToSave category.Category) (*category.Category, error) {
	return repository.saveWithExecutor(context.Background(), repository.db, categoryToSave)
}

type categoryQueryExecutor interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func (repository *CategoryRepository) saveWithExecutor(ctx context.Context, executor categoryQueryExecutor, categoryToSave category.Category) (*category.Category, error) {
	var savedCategory category.Category
	query := `INSERT INTO categories (name, normalized_name, enabled, version, icon, description, created_on, updated_on)
 VALUES ($1, $2, $3, $4, $5, $6, NOW(), NOW()) RETURNING ` + categoryColumns
	args := []any{categoryToSave.Name, categoryToSave.NormalizedName, categoryToSave.Enabled, categoryToSave.Version, categoryToSave.Icon, categoryToSave.Description}
	if categoryToSave.ID != 0 {
		query = `UPDATE categories SET name=$1, normalized_name=$2, enabled=$3, version=$4, icon=$5, description=$6, updated_on=NOW() WHERE id=$7 RETURNING ` + categoryColumns
		args = append(args, categoryToSave.ID)
	}
	err := scanCategory(executor.QueryRowContext(ctx, query, args...), &savedCategory)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, category.ErrDoesNotExist
	}
	if err != nil {
		var postgresError *pgconn.PgError
		if errors.As(err, &postgresError) && postgresError.Code == "23505" && postgresError.ConstraintName == categoryNormalizedNameUniqueConstraint {
			return nil, category.ErrAlreadyExists
		}

		return nil, fmt.Errorf("inserting category: %w", err)
	}

	return &savedCategory, nil
}

func (repository *CategoryRepository) ListAll() ([]category.Category, error) {
	rows, err := repository.db.Query(
		`SELECT ` + categoryColumns + ` FROM categories ORDER BY name ASC`,
	)
	if err != nil {
		return nil, fmt.Errorf("querying categories: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	categories := []category.Category{}
	for rows.Next() {
		var category category.Category
		if err := scanCategory(rows, &category); err != nil {
			return nil, fmt.Errorf("scanning category: %w", err)
		}

		categories = append(categories, category)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating categories: %w", err)
	}

	return categories, nil
}

func (repository *CategoryRepository) FindByNormalizedName(ctx context.Context, normalizedName string) (*category.Category, error) {
	var found category.Category
	err := scanCategory(repository.db.QueryRowContext(ctx, `SELECT `+categoryColumns+` FROM categories WHERE normalized_name=$1`, normalizedName), &found)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, category.ErrDoesNotExist
	}
	if err != nil {
		return nil, fmt.Errorf("finding category by normalized name: %w", err)
	}
	return &found, nil
}

func (repository *CategoryRepository) DeleteAll() error {
	_, err := repository.db.Exec(`DELETE FROM categories`)
	return err
}

func (repository *CategoryRepository) FindByID(ctx context.Context, id int) (*category.Category, error) {
	return repository.findWithExecutor(ctx, repository.db, id, "")
}

func (repository *CategoryRepository) findWithExecutor(ctx context.Context, executor categoryQueryExecutor, id int, lock string) (*category.Category, error) {
	var found category.Category
	err := scanCategory(executor.QueryRowContext(ctx, `SELECT `+categoryColumns+` FROM categories WHERE id=$1`+lock, id), &found)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, category.ErrDoesNotExist
	}
	if err != nil {
		return nil, fmt.Errorf("finding category: %w", err)
	}
	return &found, nil
}
