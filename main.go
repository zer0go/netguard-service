package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var Version = "development"
var db *gorm.DB

type Config struct {
	ID        uint   `gorm:"primaryKey"`
	Name      string `gorm:"uniqueIndex"`
	Value     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func main() {
	fmt.Println("NetGuard Service " + Version)

	address := os.Getenv("ADDRESS")
	if address == "" {
		address = "0.0.0.0:8080"
	}
	dsn := os.Getenv("DATABASE_URL")
	sqlDB, err := sql.Open("pgx", dsn)
	if err != nil {
		panic(err)
	}
	defer sqlDB.Close()

	db, err = gorm.Open(postgres.New(postgres.Config{
		Conn: sqlDB,
	}), &gorm.Config{
		PrepareStmt: false,
	})

	if err != nil {
		panic(err)
	}

	runMigrate := os.Getenv("DB_RUN_MIGRATIONS")
	if runMigrate == "1" {
		//db.Migrator().DropTable(&Config{})
		err := db.AutoMigrate(&Config{})
		if err != nil {
			fmt.Println(err)
		}
	}

	http.HandleFunc("/health", healthCheckHandler)
	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"success": true}`))
	})

	fmt.Println("Server starting on http://" + address)
	if err := http.ListenAndServe(address, nil); err != nil {
		panic(err)
	}
}

func healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	result := db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "name"}},
		DoUpdates: clause.AssignmentColumns([]string{"value", "updated_at"}),
	}).Create(&Config{Name: "health_check", Value: time.Now().Format(time.RFC3339Nano)})

	w.Header().Set("Content-Type", "application/json")

	if result.Error != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		w.Write([]byte(`{"success": false}`))
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"success": true}`))
}
