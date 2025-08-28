package repository

import (
	"ArthaFreestyle/go-fiber/model/domain"
	"context"
	"database/sql"
	"errors"
)

type UserRepositoryImpl struct{}

func NewUsersRepository() UserRepository{
	return &UserRepositoryImpl{}
}

func (repository *UserRepositoryImpl) Save(ctx context.Context,tx *sql.Tx,User domain.Users) (domain.Users) {
	SQL := "insert into users(username) values (?)"
	result,err := tx.ExecContext(ctx,SQL,User.Username)
	if err != nil{
		panic(err)
	}
	Id,err := result.LastInsertId()
	if err != nil{
		panic(err)
	}
	User.Id = Id
	return User
}

func (repository *UserRepositoryImpl) Update(ctx context.Context,tx *sql.Tx,User domain.Users) (domain.Users){
	SQL := "update users set username = ? where id = ?"
	_,err := tx.ExecContext(ctx,SQL,User.Username,User.Id)
	if err != nil{
		panic(err)
	}
	return User
}

func (repository *UserRepositoryImpl) Delete(ctx context.Context, tx *sql.Tx, User domain.Users){
	SQL := "delete users where id = ?"
	_,err := tx.ExecContext(ctx,SQL,User.Id)
	if err != nil{
		panic(err)
	}
}

func (repository *UserRepositoryImpl) FindById(ctx context.Context, tx *sql.Tx, UserId int64)(domain.Users,error){
	SQL := "select users where id ?"
	rows,err := tx.QueryContext(ctx,SQL,UserId)
	if err != nil {
		panic(err)
	}
	defer rows.Close()
	user := domain.Users{}
	if(rows.Next()){
		err := rows.Scan(&user.Id,&user.Username)
		if err!=nil{
			panic(err)
		}
		return user,nil
	}else{
		return user,errors.New("user not found")
	}
}

func (repostory *UserRepositoryImpl) FindAll(ctx context.Context,tx *sql.Tx)([]domain.Users){
	SQL := "select id,username from users"
	rows,err := tx.QueryContext(ctx,SQL)
	if err != nil{
		panic(err)
	}
	defer rows.Close()
	var users []domain.Users
	for rows.Next(){
		user := domain.Users{}
		err := rows.Scan(&user.Id,&user.Username)
		if err != nil{
			panic(err)
		}
		users = append(users, user)
	}
	return users
}
