package repository

import (
	"context"
	"project-2/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type AuthRepository struct {
	ctx    *context.Context
	dbPool *pgxpool.Pool
}

func NewAuthRepository(ctx *context.Context, dbPool *pgxpool.Pool) *AuthRepository {
	r := AuthRepository{
		ctx:    ctx,
		dbPool: dbPool,
	}
	return &r
}

func (r *AuthRepository) LoginUser(email string) (models.User, error) {
	q := "Select * from users where email=$1 "
	u := models.User{}
	err := r.dbPool.QueryRow(*r.ctx, q, email).
		Scan(&u.Id, &u.Name, &u.Email, &u.Password, &u.Created_At,&u.Updated_At)
	return u, err
}
