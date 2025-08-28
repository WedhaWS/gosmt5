package repository

import (
	"ArthaFreestyle/go-fiber/model/domain"
	"database/sql"
	"context"
)

type UserRepository interface{
	Save(ctx context.Context,tx *sql.Tx,User domain.Users) domain.Users
	Update(ctx context.Context, tx *sql.Tx,User domain.Users) domain.Users
	Delete(ctx context.Context, tx *sql.Tx, User domain.Users) 
	FindById(ctx context.Context, tx *sql.Tx, UserId int64) (domain.Users,error)
	FindAll(ctx context.Context, tx *sql.Tx) []domain.Users
}