package repository

import (
	"context"
	"time"

	"gourab.dev/task-manager/cmd/schema"
	service "gourab.dev/task-manager/cmd/services"
)

func CreateUser(user schema.ReqUserCreate) (*schema.User, error) {

	var newUser schema.User
	db := service.Db

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(15)*time.Second)
	defer cancel()

	err := db.QueryRow(ctx, "INSERT INTO users (email,name,password) VALUES ($1,$2,$3) RETURNING id,email,name,created_at", user.Email, user.Name, user.Password).Scan(&newUser.ID, &newUser.Email, &newUser.Name, &newUser.CreatedAt)

	if err != nil {
		return nil, err
	}

	token, err := service.GenerateJWTToken(newUser.ID)
	if err != nil {
		return nil, err
	}
	newUser.Token = token

	return &newUser, nil
}

func AlreadyExists(user schema.ReqUserCreate) (bool, error) {
	db := service.Db

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(15)*time.Second)
	defer cancel()

	var exists bool
	err := db.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)", user.Email).Scan(&exists)

	if err != nil {
		return false, err
	}

	return exists, nil
}

func GetUserByEmail(email string) (*schema.User, error) {
	db := service.Db
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(15)*time.Second)
	defer cancel()
	var newUser schema.User
	err := db.QueryRow(ctx, "SELECT * FROM users WHERE email = $1", email).Scan(&newUser.ID, &newUser.Email, &newUser.Name, &newUser.CreatedAt)

	if err != nil {
		return nil, err
	}

	return &newUser, nil
}
