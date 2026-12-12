package main

import "net/http"

// Diisi di issue #2: register, login, logout, session, requireLogin, requireAdmin.

func (a *App) registerAuthRoutes(mux *http.ServeMux) {}

// currentUser mengembalikan user yang login, atau nil.
func currentUser(r *http.Request) *User {
	return nil
}
