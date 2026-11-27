package main

import (
	"net/http"

	"github.com/justinas/alice"
)

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	diffaultMiddleware := alice.New(app.recoverPanic, app.logger).Then(mux)
	secureMiddleware := alice.New(app.session.Enable, app.auth)

	mux.Handle("/public/", http.StripPrefix("/public/", http.FileServer(http.Dir(app.publicPath))))
	mux.Handle("/", secureMiddleware.ThenFunc(app.home))
	mux.Handle("/login", secureMiddleware.ThenFunc(app.login))
	mux.Handle("/register", secureMiddleware.ThenFunc(app.register))
	mux.Handle("/submit", secureMiddleware.Append(app.requireAuth).ThenFunc(app.submit))
	mux.Handle("/vote", secureMiddleware.Append(app.requireAuth).ThenFunc(app.vote))
	mux.Handle("/posts", secureMiddleware.Append(app.requireAuth).ThenFunc(app.postsView))
	mux.Handle("/comments", secureMiddleware.Append(app.requireAuth).ThenFunc(app.comments))
	mux.Handle("/comments/delete", secureMiddleware.Append(app.requireAuth).ThenFunc(app.deleteComment))
	mux.HandleFunc("/about", app.about)
	mux.HandleFunc("/contact", app.contact)

	//handler := app.recoverPanic(app.logger(app.session.Enable(mux)))

	return diffaultMiddleware
}
