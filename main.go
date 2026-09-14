package main

import (
	"goInit/repository"
	"goInit/server/api"
	"goInit/usecase"
)

func main() {
	// uuid

	// db init

	// repo
	userRepo := repository.NewUserRepository()

	// usecase
	userUsecase := usecase.NewUserUsecase(userRepo)

	api.Init(&userUsecase)

	// 測試一下push
}
