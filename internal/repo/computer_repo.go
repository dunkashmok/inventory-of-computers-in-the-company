package repo

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"inventory/internal/models"
)

type ComputerRepo struct {
	pool *pgxpool.Pool
}

func NewComputerRepo(pool *pgxpool.Pool) *ComputerRepo {
	return &ComputerRepo{pool: pool}
}

func (r *ComputerRepo) Create(ctx context.Context, c *models.Computer) (int, error) {
	query := `
		INSERT INTO computers (
			inventory_number, hostname, manufacturer, model, cpu, ram_gb, storage_gb, 
			os, status, location_id, employee_id, purchase_date, warranty_until, notes
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14
		) RETURNING id`

	var id int
	err := r.pool.QueryRow(ctx, query,
		c.InventoryNumber, c.Hostname, c.Manufacturer, c.Model, c.CPU, c.RAMGb, c.StorageGb,
		c.OS, c.Status, c.LocationID, c.EmployeeID, c.PurchaseDate, c.WarrantyUntil, c.Notes,
	).Scan(&id)

	if err != nil {
		return 0, fmt.Errorf("create computer: %w", err)
	}
	return id, nil
}

func (r *ComputerRepo) Get(ctx context.Context, id int) (*models.Computer, error) {
	query := `
		SELECT id, inventory_number, hostname, manufacturer, model, cpu, ram_gb, storage_gb,
		       os, status, location_id, employee_id, purchase_date, warranty_until, notes,
		       created_at, updated_at
		FROM computers WHERE id = $1`

	var c models.Computer
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&c.ID, &c.InventoryNumber, &c.Hostname, &c.Manufacturer, &c.Model, &c.CPU, &c.RAMGb, &c.StorageGb,
		&c.OS, &c.Status, &c.LocationID, &c.EmployeeID, &c.PurchaseDate, &c.WarrantyUntil, &c.Notes,
		&c.CreatedAt, &c.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil // Компьютер не найден, возвращаем nil без ошибки
		}
		return nil, fmt.Errorf("get computer: %w", err)
	}
	return &c, nil
}

func (r *ComputerRepo) List(ctx context.Context, search string) ([]models.Computer, error) {
	query := `
		SELECT id, inventory_number, hostname, manufacturer, model, cpu, ram_gb, storage_gb,
		       os, status, location_id, employee_id, purchase_date, warranty_until, notes,
		       created_at, updated_at
		FROM computers 
		WHERE hostname ILIKE $1 OR inventory_number ILIKE $1
		ORDER BY id DESC`

	pattern := "%" + search + "%"
	rows, err := r.pool.Query(ctx, query, pattern)
	if err != nil {
		return nil, fmt.Errorf("list computers: %w", err)
	}
	defer rows.Close()

	var computers []models.Computer
	for rows.Next() {
		var c models.Computer
		err := rows.Scan(
			&c.ID, &c.InventoryNumber, &c.Hostname, &c.Manufacturer, &c.Model, &c.CPU, &c.RAMGb, &c.StorageGb,
			&c.OS, &c.Status, &c.LocationID, &c.EmployeeID, &c.PurchaseDate, &c.WarrantyUntil, &c.Notes,
			&c.CreatedAt, &c.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan computer: %w", err)
		}
		computers = append(computers, c)
	}
	return computers, rows.Err()
}

func (r *ComputerRepo) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM computers WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete computer: %w", err)
	}
	return nil
}

func (r *ComputerRepo) Update(ctx context.Context, c *models.Computer) error {
	query := `
		UPDATE computers SET 
			inventory_number = $1, hostname = $2, manufacturer = $3, model = $4, cpu = $5,
			ram_gb = $6, storage_gb = $7, os = $8, status = $9, location_id = $10,
			employee_id = $11, purchase_date = $12, warranty_until = $13, notes = $14,
			updated_at = now()
		WHERE id = $15`

	_, err := r.pool.Exec(ctx, query,
		c.InventoryNumber, c.Hostname, c.Manufacturer, c.Model, c.CPU, c.RAMGb, c.StorageGb,
		c.OS, c.Status, c.LocationID, c.EmployeeID, c.PurchaseDate, c.WarrantyUntil, c.Notes, c.ID,
	)
	if err != nil {
		return fmt.Errorf("update computer: %w", err)
	}
	return nil
}