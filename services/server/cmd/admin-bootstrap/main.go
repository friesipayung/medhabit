// Command admin-bootstrap membuat akun admin awal.
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/friesipayung/medhabit/services/server/internal/auth"
	"github.com/friesipayung/medhabit/services/server/internal/db"
)

func main() {
	email := flag.String("email", "", "email admin")
	password := flag.String("password", "", "password admin (kosong: baca ADMIN_PASSWORD atau stdin)")
	name := flag.String("name", "Admin", "nama tampilan")
	scopes := flag.String("scope", "", "scope dipisah koma: users,catalog,notifications,reports (kosong=penuh)")
	flag.Parse()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		fmt.Fprintln(os.Stderr, "DATABASE_URL wajib diisi")
		os.Exit(1)
	}
	if *email == "" {
		fmt.Fprintln(os.Stderr, "-email wajib diisi")
		os.Exit(1)
	}
	pw := *password
	if pw == "" {
		pw = os.Getenv("ADMIN_PASSWORD")
	}
	if pw == "" {
		fmt.Fprint(os.Stderr, "password admin: ")
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil && !strings.Contains(err.Error(), "EOF") {
			fmt.Fprintln(os.Stderr, "gagal membaca password:", err)
			os.Exit(1)
		}
		pw = strings.TrimRight(line, "\r\n")
	}
	var scopeList []string
	if strings.TrimSpace(*scopes) != "" {
		for _, s := range strings.Split(*scopes, ",") {
			scopeList = append(scopeList, strings.TrimSpace(s))
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, err := db.Open(ctx, dsn)
	if err != nil {
		slog.Error("database", "err", err)
		os.Exit(1)
	}
	defer pool.Close()
	svc := auth.NewService(pool, strings.Repeat("bootstrap-unused", 3))
	user, err := svc.CreateAdmin(ctx, *name, *email, pw, scopeList)
	if err != nil {
		slog.Error("bootstrap admin gagal", "err", err)
		os.Exit(1)
	}
	fmt.Printf("admin dibuat: id=%s email=%s role=%s\n", user.ID, user.Email, user.Role)
}
