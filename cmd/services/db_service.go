package service

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

var Db *pgxpool.Pool

func NewDBService() {
	godotenv.Load()
	dblink := fmt.Sprintf("host=%s user=%s password=%s dbname=postgres port=5432 sslmode=disable TimeZone=Asia/Shanghai", os.Getenv("host"), os.Getenv("user"), os.Getenv("password"))
	conn, err := pgxpool.New(context.Background(), dblink)
	if err != nil {
		panic(err)
	}
	err = conn.Ping(context.Background())
	if err != nil {
		log.Fatalf("Query failed: %v", err)
	}
	ctx := context.Background()
	sql, err := os.ReadFile("cmd/database/table_schema.sql")
	if err != nil {
		log.Fatalf("Failed to read SQL file: %v", err)
	}
	_, err = conn.Exec(ctx, string(sql))
	if err != nil {
		log.Fatalf("Failed to execute SQL: %v", err)
	}
	log.Println("========= Connected to DB =========")
	Db = conn
}
