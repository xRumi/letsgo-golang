package main

import (
	"net/http"

	"github.com/justinas/alice"
	"letsgo.rumi/ui"
)

// routes() sets all the routes for the server.
func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	// Static files route. We don't want middlewares here.
	mux.Handle("GET /static/", http.FileServerFS(ui.EmbedFiles))
	mux.HandleFunc("GET /ping", app.ping)

	// Unprotected middlewares: session, nosurf
	dynamic := alice.New(app.sessionManager.LoadAndSave, app.noSurf, app.authenticate)

	mux.Handle("GET /{$}", dynamic.ThenFunc(app.home))
	mux.Handle("GET /snippet/view/{id}", dynamic.ThenFunc(app.snippetView))
	mux.Handle("GET /snippet/latest", dynamic.ThenFunc(app.snippetLatest))

	// User authentication routes.
	mux.Handle("GET /user/signup", dynamic.ThenFunc(app.userSignup))
	mux.Handle("POST /user/signup", dynamic.ThenFunc(app.userSignupPost))
	mux.Handle("GET /user/login", dynamic.ThenFunc(app.userLogin))
	mux.Handle("POST /user/login", dynamic.ThenFunc(app.userLoginPost))
	mux.Handle("POST /user/logout", dynamic.ThenFunc(app.userLogoutPost))

	// Protected authenticated-only middleware.
	protected := dynamic.Append(app.requireAuthentication)

	// Snippet routes.
	mux.Handle("GET /snippet/create", protected.ThenFunc(app.snippetCreate))
	mux.Handle("POST /snippet/create", protected.ThenFunc(app.snippetCreatePost))

	// Middleware chain.
	standard := alice.New(app.recoverPanic, app.logRequest, commonHeaders)

	return standard.Then(mux)
}
