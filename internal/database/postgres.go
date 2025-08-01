package database

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5"
)

// ConnectDB membuat dan mengembalikan koneksi ke database PostgreSQL.
func ConnectDB() *pgx.Conn {
	// Ganti PASSWORD_ANDA dengan password user 'postgres' Anda yang sebenarnya.
	// Port diubah ke 5433 sesuai dengan pesan error Anda.
	connString := "postgres://postgres:postgres@localhost:5433/todo_db?sslmode=disable"

	conn, err := pgx.Connect(context.Background(), connString)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Gagal terhubung ke database: %v\n", err)
		os.Exit(1)
	}

	log.Println("Berhasil terhubung ke database PostgreSQL!")
	return conn
}
