package main

import (
	"context"
	"net/http"
)

// Anggota 3 (mdaffarg): dashboard dan ulasan. Lihat docs/DESAIN.md bagian 9.

func (a *App) registerDashboardRoutes(mux *http.ServeMux) {}

type Review struct {
	UserName string
	Rating   int
	Comment  string
}

// reviewsByRoom dipakai Anggota 1 di halaman detail ruangan. Diisi oleh Anggota 3.
func (a *App) reviewsByRoom(ctx context.Context, roomID int) ([]Review, error) {
	return nil, nil
}
