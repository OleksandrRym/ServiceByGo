package service

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/gommon/log"
)

type Database struct {
}

func (d *Database) New() *Database {
	return &Database{}
}

func (d *Database) GetTime() {

	dsn := "postgres://rimaroleksandr@localhost:5432/postgres?sslmode=disable"

	db, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	err = db.Ping(context.Background())
	if err != nil {
		log.Fatal("DB not reachable:", err)
	}

	var now time.Time
	err = db.QueryRow(context.Background(), "SELECT now()").Scan(&now)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Connected! Time:", now)
}
