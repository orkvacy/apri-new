// Command create-admin creates (or updates) an admin user. The password is
// read from stdin, never from arguments.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"apri/api/internal/auth"
	"apri/api/internal/config"
	"apri/api/internal/db"
)

func main() {
	email := flag.String("email", "", "email address")
	name := flag.String("name", "", "display name")
	role := flag.String("role", "admin", "admin or super_admin")
	flag.Parse()

	if *email == "" || *name == "" {
		log.Fatal("usage: create-admin -email a@b -name \"X\" -role super_admin (password via stdin)")
	}
	if *role != "admin" && *role != "super_admin" {
		log.Fatal("role must be admin or super_admin")
	}
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseDSN == "" {
		log.Fatal("DATABASE_DSN is required")
	}

	fmt.Fprint(os.Stderr, "Password (min 10 karakter): ")
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	pw := strings.TrimRight(line, "\r\n")
	if len(pw) < 10 {
		log.Fatal("password minimal 10 karakter")
	}
	hash, err := auth.HashPassword(pw)
	if err != nil {
		log.Fatal(err)
	}
	d, err := db.Open(cfg.DatabaseDSN)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer d.Close()
	_, err = d.Exec(`
INSERT INTO users (name, email, password_hash, role, is_active, email_verified_at)
VALUES (?, ?, ?, ?, 1, UTC_TIMESTAMP())
ON DUPLICATE KEY UPDATE name = VALUES(name), password_hash = VALUES(password_hash),
  role = VALUES(role), is_active = 1`, *name, *email, hash, *role)
	if err != nil {
		log.Fatalf("insert: %v", err)
	}
	fmt.Fprintf(os.Stderr, "OK: %s (%s)\n", *email, *role)
}
