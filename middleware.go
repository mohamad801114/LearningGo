package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
)

type contextKey string

const (
	contextAuthKey contextKey = contextKey("auth")
	contextUserKey contextKey = contextKey("user_auth")
)

func (app *application) logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		app.infoLog.Printf("%s-%s-%s-%s", r.RemoteAddr, r.Method, r.URL.RequestURI(), r.Proto)
		next.ServeHTTP(w, r)
	})
}

func (app *application) recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				w.Header().Set("Connection", "close")
				app.serverError(w, fmt.Errorf("%s", err))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func (app *application) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !app.isAuthinticated(r) {
			http.Redirect(w, r, fmt.Sprintf("/login?redirectTo=%s", r.URL.Path), http.StatusSeeOther)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		next.ServeHTTP(w, r)
	})
}

func (app *application) isAuthinticated(r *http.Request) bool {
	isAuth, ok := r.Context().Value(contextAuthKey).(bool)
	if !ok {
		return false
	}
	return isAuth
}

func (app *application) auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		exists := app.session.Exists(r, loggedInUserKey)
		if !exists {
			ctx := context.WithValue(r.Context(), contextAuthKey, false)
			next.ServeHTTP(w, r.WithContext(ctx))
			return
		}
		u, err := app.UserRepo.GetUserByEmail(app.session.GetString(r, loggedInUserKey))
		if errors.Is(err, sql.ErrNoRows) {
			app.session.Remove(r, loggedInUserKey)
			next.ServeHTTP(w, r)
			return
		} else if err != nil {
			app.serverError(w, err)
			return
		}
		ctx := context.WithValue(r.Context(), contextAuthKey, true)
		ctx = context.WithValue(ctx, contextUserKey, u)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
