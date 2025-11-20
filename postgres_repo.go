package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
)

type PostgresRepository struct {
	db *bun.DB
}

func NewPostgresRepository(db *bun.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (repo *PostgresRepository) CreateEmployee(emp Employee) error {
	if _, err := repo.db.
		NewInsert().
		Model(&emp).
		Exec(context.Background()); err != nil {
		var pgErr pgdriver.Error
		if errors.As(err, &pgErr) && pgErr.Field('C') == "23505" {
			return errDuplicateEmployee
		}
		return err
	}
	return nil
}

func (repo *PostgresRepository) ReadEmployees() ([]Employee, error) {
	var employees = make([]Employee, 0)
	if err := repo.db.
		NewSelect().
		Table("employees").
		Scan(context.Background(), &employees); err != nil {
		return nil, err
	}
	return employees, nil
}

func (repo *PostgresRepository) ReadEmployee(id string) (Employee, error) {
	var employee Employee
	if err := repo.db.
		NewSelect().
		Table("employees").
		Where("id = ?", id).
		Scan(context.Background(), &employee); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Employee{}, errEmployeeNotFound
		}
		return Employee{}, err
	}
	return employee, nil
}

func (repo *PostgresRepository) UpdateEmployee(emp Employee) error {
	res, err := repo.db.
		NewUpdate().
		Model(&emp).
		Column("id", "name", "phone", "department", "post", "salary", "updated_at").
		Where("id = ?", emp.ID).
		Exec(context.Background())
	if err != nil {
		return err
	}

	rowAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowAffected == 0 {
		return errEmployeeNotFound
	}
	return nil
}

func (repo *PostgresRepository) DeleteEmployee(id string) error {
	res, err := repo.db.
		NewDelete().
		Table("employees").
		Where("id = ?", id).
		Exec(context.Background())
	if err != nil {
		return err
	}

	rowAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowAffected == 0 {
		return errEmployeeNotFound
	}
	return nil
}

func connectPostgresDB(host string, port int, username string, password string, dbname string) (*bun.DB, error) {
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable", username, password, host, port, dbname)

	sqlDB := sql.OpenDB(pgdriver.NewConnector(pgdriver.WithDSN(dsn)))

	if err := sqlDB.Ping(); err != nil {
		return nil, err
	}

	db := bun.NewDB(sqlDB, pgdialect.New())
	return db, nil
}
