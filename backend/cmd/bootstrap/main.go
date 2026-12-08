package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/term"
	"toko-berkah-pos/backend/internal/accounts"
)

func run() error {
	var i accounts.Input
	flag.StringVar(&i.Username, "username", "", "Nama pengguna Pengelola pertama")
	flag.StringVar(&i.DisplayName, "display-name", "", "Nama tampilan")
	flag.Parse()
	if i.Username == "" || i.DisplayName == "" {
		flag.Usage()
		return errors.New("isi username dan display-name")
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL wajib diisi")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return errors.New("konfigurasi database tidak valid")
	}
	defer pool.Close()
	fmt.Fprint(os.Stderr, "Kata sandi: ")
	pw, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return errors.New("gunakan terminal interaktif untuk memasukkan kata sandi")
	}
	i.Password = string(pw)
	clear(pw)
	err = accounts.Bootstrap(ctx, pool, i)
	if err != nil && !errors.Is(err, accounts.ErrInvalid) && !errors.Is(err, accounts.ErrInitialized) {
		return errors.New("bootstrap gagal; periksa koneksi, izin, dan versi skema")
	}
	return err
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("Akun Pengelola pertama dibuat.")
}
