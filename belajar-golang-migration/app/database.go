package app

import (
	"belajar-golang-restful-api/helper"
	"database/sql"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func NewDB() *sql.DB {
	db, err := sql.Open("mysql", "root:1234@tcp(localhost:3306)/belajar_golang_migration")
	helper.PanicIfError(err)

	db.SetMaxIdleConns(5)
	db.SetMaxOpenConns(20)
	db.SetConnMaxLifetime(60 * time.Minute)
	db.SetConnMaxIdleTime(60 * time.Minute)

	return db
}

// migrate -database "mysql://root:1234@tcp(localhost:3306)/belajar_golang_migration" -path db/migrations up

// migrate -database "mysql://root:1234@tcp(localhost:3306)/belajar_golang_migration" -path db/migrations down

// migrate create -ext sql -dir db/migrations create_table_first
// migrate create -ext sql -dir db/migrations create_table_second
// migrate create -ext sql -dir db/migrations create_table_third

// migrate -database "mysql://root:1234@tcp(localhost:3306)/belajar_golang_migration" -path db/migrations version

// migrate -database "mysql://root:1234@tcp(localhost:3306)/belajar_golang_migration" -path db/migrations force 20261212133701