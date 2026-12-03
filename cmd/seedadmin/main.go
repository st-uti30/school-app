// Run once after importing database.sql:
//
//	ADMIN_USERNAME=admin ADMIN_PASSWORD='choose-a-strong-password' go run ./cmd/seedadmin
//
// Windows PowerShell:
//
//	$env:ADMIN_USERNAME="admin"; $env:ADMIN_PASSWORD="choose-a-strong-password"; go run ./cmd/seedadmin
package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	username := os.Getenv("ADMIN_USERNAME")
	password := os.Getenv("ADMIN_PASSWORD")
	if username == "" || password == "" {
		log.Fatal("Set ADMIN_USERNAME and ADMIN_PASSWORD environment variables.")
	}
	if len(password) < 12 || len(password) > 72 {
		log.Fatal("Admin password must be between 12 and 72 bytes.")
	}
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "root:@tcp(127.0.0.1:3306)/db_school?charset=utf8mb4&parseTime=true"
	}
	conn, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	if err := conn.Ping(); err != nil {
		log.Fatal(err)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal(err)
	}
	_, err = conn.Exec("INSERT INTO users (username, password, role) VALUES (?, ?, ?)",
		username, string(hash), "admin")
	if me, ok := err.(*mysql.MySQLError); ok && me.Number == 1062 {
		fmt.Println("That username already exists. No changes made.")
		return
	}
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Admin account created. Password stored as a bcrypt hash.")
}
