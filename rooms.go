package main

import "net/http"

// Anggota 1 (nur33eee): ruangan. Lihat docs/DESAIN.md bagian 7.

func (a *App) registerRoomRoutes(mux *http.ServeMux) {
	// Sementara: halaman awal kosong supaya aplikasi bisa dibuka. Ganti dengan daftar ruangan.
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		render(w, r, "home", nil)
	})
}
