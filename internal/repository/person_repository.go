package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/anikSomjitchob/accountSave/internal/model"
	"github.com/jmoiron/sqlx"
)

type PersonRepository interface {
	Insert(ctx context.Context, p *model.Person) (int, error)
	GetByID(ctx context.Context, id int) (*model.Person, error)
	List(ctx context.Context) ([]model.Person, error)
}

type personRepo struct {
	db *sqlx.DB
}

func NewPersonRepository(db *sqlx.DB) PersonRepository {
	return &personRepo{db: db}
}

func (r *personRepo) Insert(ctx context.Context, p *model.Person) (int, error) {
	var id int
	q := `INSERT INTO person (first_name, last_name, address, birth_date) VALUES ($1,$2,$3,$4) RETURNING id`
	row := r.db.QueryRowContext(ctx, q, p.FirstName, p.LastName, p.Address, p.BirthDate)
	if err := row.Scan(&id); err != nil {
		if err == sql.ErrNoRows {
			return 0, nil
		}
		return 0, fmt.Errorf("insert: %w", err)
	}
	return id, nil
}

func (r *personRepo) GetByID(ctx context.Context, id int) (*model.Person, error) {
	var p model.Person
	q := `SELECT id, first_name, last_name, address, birth_date FROM person WHERE id=$1`
	if err := r.db.GetContext(ctx, &p, q, id); err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *personRepo) List(ctx context.Context) ([]model.Person, error) {
	var out []model.Person
	q := `SELECT id, first_name, last_name, address, birth_date FROM person ORDER BY id`
	if err := r.db.SelectContext(ctx, &out, q); err != nil {
		return nil, err
	}
	return out, nil
}
