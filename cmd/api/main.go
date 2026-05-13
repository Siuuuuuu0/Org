package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"org-api/internal/config"
	"org-api/internal/db"
	"org-api/internal/handler"
	"org-api/internal/logger"
	"org-api/internal/repository"
	"org-api/internal/service"
)

func main() {
	logger.Init()

	cfg := config.Load()

	gormDB, err := db.Connect(cfg.DBDSN)
	if err != nil {
		logger.Log.Fatalf("database connection failed: %v", err)
	}

	departmentRepo := repository.NewDepartmentRepository(gormDB)
	employeeRepo := repository.NewEmployeeRepository(gormDB)
	orgService := service.NewOrgService(departmentRepo, employeeRepo)
	h := handler.NewHandler(orgService)

	server := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           h.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	logger.Log.Println("server started on :" + cfg.AppPort)
	log.Fatal(server.ListenAndServe())
}

func getenv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
