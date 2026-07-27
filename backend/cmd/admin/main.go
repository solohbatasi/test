package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"syscall"

	"github.com/jackc/pgx/v5/pgconn"
	authdomain "github.com/kadilabs/kadi-labs/backend/internal/auth"
	"github.com/kadilabs/kadi-labs/backend/internal/config"
	"github.com/kadilabs/kadi-labs/backend/internal/database"
	"golang.org/x/term"
)

func main() {
	if len(os.Args) != 2 || os.Args[1] != "create-superuser" {
		fmt.Fprintln(os.Stderr, "usage: go run ./cmd/admin create-superuser")
		os.Exit(2)
	}
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "invalid configuration")
		os.Exit(1)
	}
	reader := bufio.NewReader(os.Stdin)
	name := prompt(reader, "Full name: ")
	email := strings.ToLower(prompt(reader, "Email: "))
	fmt.Fprint(os.Stderr, "Password: ")
	passwordBytes, err := term.ReadPassword(int(syscall.Stdin))
	fmt.Fprintln(os.Stderr)
	if err != nil {
		fmt.Fprintln(os.Stderr, "could not read password securely")
		os.Exit(1)
	}
	password := string(passwordBytes)
	for i := range passwordBytes {
		passwordBytes[i] = 0
	}
	if len(strings.TrimSpace(name)) < 2 || !strings.Contains(email, "@") {
		fmt.Fprintln(os.Stderr, "name or email is invalid")
		os.Exit(1)
	}
	hash, err := authdomain.HashPassword(password)
	password = ""
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	ctx := context.Background()
	pool, err := database.Open(ctx, cfg.Database.URL, cfg.Database.MinConnections, cfg.Database.MaxConnections)
	if err != nil {
		fmt.Fprintln(os.Stderr, "database unavailable")
		os.Exit(1)
	}
	defer pool.Close()
	tx, err := pool.Begin(ctx)
	if err != nil {
		fail()
	}
	defer tx.Rollback(ctx)
	var id string
	err = tx.QueryRow(ctx, `INSERT INTO users(full_name,email,password_hash) VALUES($1,$2,$3) RETURNING id::text`, strings.TrimSpace(name), email, hash).Scan(&id)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		fmt.Fprintln(os.Stderr, "a user with that email already exists")
		os.Exit(1)
	}
	if err != nil {
		fail()
	}
	tag, err := tx.Exec(ctx, `INSERT INTO user_roles(user_id,role_id,assigned_by) SELECT $1,id,$1 FROM roles WHERE key='super_administrator'`, id)
	if err != nil || tag.RowsAffected() != 1 {
		fail()
	}
	_, err = tx.Exec(ctx, `INSERT INTO audit_logs(actor_user_id,action,target_type,target_id,outcome,metadata) VALUES($1,'users.bootstrap_superuser','user',$1,'success','{}')`, id)
	if err != nil {
		fail()
	}
	if err = tx.Commit(ctx); err != nil {
		fail()
	}
	fmt.Fprintln(os.Stdout, "Super Administrator created.")
}
func prompt(r *bufio.Reader, label string) string {
	fmt.Fprint(os.Stderr, label)
	v, _ := r.ReadString('\n')
	return strings.TrimSpace(v)
}
func fail() { fmt.Fprintln(os.Stderr, "could not create Super Administrator"); os.Exit(1) }
