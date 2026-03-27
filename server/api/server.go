package api

import (
	"goInit/domain"
	"goInit/server/api/handler"
	"log"

	"github.com/gin-gonic/gin"
)

func Init(userUsecase *domain.UserUsecase) {
	r := gin.Default()

	// handler
	userHandler := handler.NewUserHandler(*userUsecase)

	// router
	r.GET("/users/:id", userHandler.GetById)

	log.Println("server started :8080")
	r.Run(":80")
}
