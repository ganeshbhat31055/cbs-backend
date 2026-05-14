package main

import (
	"cbs-backend/Controller"
	"cbs-backend/Middleware"
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	gormmysql "gorm.io/driver/mysql"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// This a CBS backend service for handling from ERP system, Interface system.
// It handles payment processing, ledger management, audit logging, and scheduled jobs

var db *sql.DB
var rdb *redis.Client
var db1 *gorm.DB
var localDb *gorm.DB

func DbSetup() {
	dsn := "phpmyadmin:Phpmyadmin@123@tcp(127.0.0.1:3306)/kadamba?parseTime=true"

	var err error
	db1, err = gorm.Open(gormmysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("GORM DB open error: %v", err)
	}
	localDb = db1

	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("DB open error: %v", err)
	}

	db.SetMaxOpenConns(50)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("DB ping failed: %v", err)
	}

	log.Println("Database connected successfully")

	// Connect to the Redis server
	rdb = redis.NewClient(&redis.Options{
		Addr:     "localhost:6379", // Redis server address
		Password: "",               // No password
		DB:       0,                // Use the default DB
	})

	log.Println("Redis connected successfully")
}

func Setup() {

	router := gin.New()

	// Recovery middleware (prevents crash on panic)
	router.Use(gin.Recovery())

	router.POST("/customer_check", func(context *gin.Context) {
		Controller.CustomerController{}.CheckCustomer(context, db)
	})
	router.POST("/save-customer", func(context *gin.Context) {
		Controller.CustomerController{}.CreateCustomer(context, db1, localDb)
	})
	router.POST("/pigmy/create", func(context *gin.Context) {
		Controller.PigmyController{}.CreatePigmy(context, db1, localDb)
	})

	router.Use(Middleware.HMACAuthMiddleware(db, rdb))

	customerGroup := router.Group("/customer")
	loanGroup := router.Group("/loan")

	daybookGroup := router.Group("/daybook")

	customerGroup.GET("/status/:customer_id", func(ctx *gin.Context) {
		Controller.CustomerController{}.CustomerStatus(ctx, db)
	})

	daybookGroup.GET("/show", func(ctx *gin.Context) {
		Controller.DaybookController{}.ShowDaybook(ctx, db)
	})

	loanGroup.POST("/create", func(ctx *gin.Context) {
		Controller.LoanController{}.CreateLoanAccount(ctx, db)
	})

	// Start server on port 8053
	if err := router.Run(":8053"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func main() {
	fmt.Print(Controller.BranchController{}.CreateCbsNumber("60", "5", "456"))
	DbSetup()
	Setup()
}
