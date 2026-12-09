package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

var db *pgxpool.Pool

func initDB() {
	connString := "postgres://gin_user:gin1234@localhost:5432/gin_backend"

	cfg, err := pgxpool.ParseConfig(connString)
	if err != nil {
		log.Fatalf("Invalid connection string %v", connString)
	}
	cfg.MaxConns = 5

	db, err = pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		log.Fatalf("Unable to create connection pool %v", err)
	}

	if err := db.Ping(context.Background()); err != nil {
		log.Fatalf("unable to reach database %v", err)
	}

	fmt.Println("connected to postgre")
}

func main() {
	router := gin.Default()

	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{"http://localhost:5173"},
		AllowMethods: []string{"GET", "POST", "PATCH", "DELETE"},
		AllowHeaders: []string{"Content-Type"},
	}))

	initDB()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":   "healthy",
			"database": "connected",
		})
	})

	userRouter := router.Group("/user")

	userRouter.POST("/register", register)
	userRouter.POST("/login", login)

	router.Run(":4000")
}
