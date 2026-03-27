package repository

import (
	"goInit/domain"
)

type UserRepository struct {
	// db *sql.DB
}

func NewUserRepository() domain.UserRepository {
	return &UserRepository{}
}

func (ur *UserRepository) GetById(id int64) (*domain.User, error) {
	return &domain.User{
		Id:       id,
		Username: "test",
	}, nil
}
