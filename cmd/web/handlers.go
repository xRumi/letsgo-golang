package main

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"letsgo.rumi/internal/models"
	"letsgo.rumi/internal/validator"
)

// home() route handler for the homepage.
func (app *application) home(w http.ResponseWriter, r *http.Request) {
	data := app.newTemplateData(r)
	app.render(w, r, http.StatusOK, "home.tmpl", data)
}

// ping() pong.
func (app *application) ping(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("OK"))
}

// userLoginPost() route handler for signup page.
func (app *application) userSignup(w http.ResponseWriter, r *http.Request) {
	// Redirect to home page if already logged in.
	if app.isAuthenticated(r) {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	data := app.newTemplateData(r)
	data.Form = UserSignupForm{}
	app.render(w, r, http.StatusOK, "user/signup.tmpl", data)
}

type UserSignupForm struct {
	Name                string `form:"name"`
	Email               string `form:"email"`
	Password            string `form:"password"`
	validator.Validator `form:"-"`
}

// userLoginPost() route handler for signup.
func (app *application) userSignupPost(w http.ResponseWriter, r *http.Request) {
	var form UserSignupForm
	err := app.decodePostForm(r, &form)
	if err != nil {
		app.clientError(w, http.StatusBadRequest)
		return
	}

	form.CheckField(validator.NotBlank(form.Name), "name", "This field cannot be blank")
	form.CheckField(validator.NotBlank(form.Email), "email", "This field cannot be blank")
	form.CheckField(validator.NotBlank(form.Password), "password", "This field cannot be blank")
	form.CheckField(validator.Matches(form.Email, validator.EmailRX), "email", "This field must be a valid email address")
	form.CheckField(validator.MinChars(form.Password, 8), "password", "This field must be at least 8 characters long")

	if !form.Valid() {
		app.formError(w, r, "user/signup.tmpl", form)
		return
	}

	// Try to create a new user record in the database. If the email already
	// exists then add an error message to the form and re-display it.
	err = app.users.Insert(form.Name, form.Email, form.Password)
	if err != nil {
		if errors.Is(err, models.ErrDuplicateEmail) {
			form.AddFieldError("email", "Email address is already in use")
			app.formError(w, r, "user/signup.tmpl", form)
		} else {
			app.serverError(w, r, err)
		}
		return
	}

	// Flash message.
	app.sessionManager.Put(r.Context(), "flash", "Your signup was successful. Please log in")

	// Redirect to the login page.
	http.Redirect(w, r, "/user/login", http.StatusSeeOther)
}

type UserLoginForm struct {
	Email               string `form:"email"`
	Password            string `form:"password"`
	validator.Validator `form:"-"`
}

// userLoginPost() route handler for login page.
func (app *application) userLogin(w http.ResponseWriter, r *http.Request) {
	// Redirect to home page if already logged in.
	if app.isAuthenticated(r) {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	data := app.newTemplateData(r)
	data.Form = UserLoginForm{}
	app.render(w, r, http.StatusOK, "user/login.tmpl", data)
}

// userLoginPost() route handler for login.
func (app *application) userLoginPost(w http.ResponseWriter, r *http.Request) {
	form := UserLoginForm{}
	err := app.decodePostForm(r, &form)
	if err != nil {
		app.clientError(w, http.StatusBadRequest)
		return
	}

	form.CheckField(validator.NotBlank(form.Email), "email", "This field cannot be blank")
	form.CheckField(validator.NotBlank(form.Password), "password", "This field cannot be blank")

	if !form.Valid() {
		app.formError(w, r, "user/login.tmpl", form)
		return
	}

	id, err := app.users.Authenticate(form.Email, form.Password)
	if err != nil {
		if errors.Is(err, models.ErrInvalidCredentials) {
			form.AddNonFieldError("Email or password is incorrect")
			app.formError(w, r, "user/login.tmpl", form)
			return
		}
		app.serverError(w, r, err)
		return
	}

	// Generate a new session id but retain any data associated with the
	// session.
	err = app.sessionManager.RenewToken(r.Context())
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	// Store authenticated user id.
	app.sessionManager.Put(r.Context(), "authenticatedUserId", id)

	// Get user by id.
	user, err := app.users.Get(id)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	// Flash message.
	app.sessionManager.Put(r.Context(), "flash", "Logged in as "+user.Name)

	// Redirect to home page.
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// userLogoutPost() route handler for logout.
func (app *application) userLogoutPost(w http.ResponseWriter, r *http.Request) {
	err := app.sessionManager.RenewToken(r.Context())
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	// Remove user id from session.
	app.sessionManager.Remove(r.Context(), "authenticatedUserId")

	// Flash message.
	app.sessionManager.Put(r.Context(), "flash", "You've been logged out")

	// Redirect to home page.
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// snippetView() route handler for viewing snippet.
func (app *application) snippetView(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		http.NotFound(w, r)
		return
	}

	snippet, err := app.snippets.Get(id)
	if err != nil {
		if errors.Is(err, models.ErrNoRecord) {
			http.NotFound(w, r)
		} else {
			app.serverError(w, r, err)
		}
		return
	}

	data := app.newTemplateData(r)
	data.Snippet = snippet

	app.render(w, r, http.StatusOK, "snippetView.tmpl", data)
}

type SnippetCreateForm struct {
	Title               string `form:"title"`
	Content             string `form:"content"`
	Expires             int    `form:"expires"`
	validator.Validator `form:"-"`
}

// snippetCreate() route handler.
func (app *application) snippetCreate(w http.ResponseWriter, r *http.Request) {
	form := SnippetCreateForm{
		Expires: 365,
	}
	data := app.newTemplateData(r)
	data.Form = form

	app.render(w, r, http.StatusOK, "snippetCreate.tmpl", data)
}

// snippetCreatePost() route handler.
func (app *application) snippetCreatePost(w http.ResponseWriter, r *http.Request) {
	var form SnippetCreateForm
	err := app.decodePostForm(r, &form)
	if err != nil {
		app.clientError(w, http.StatusBadRequest)
		return
	}

	// Validate user inputs.
	form.CheckField(validator.NotBlank(form.Title), "title", "This field cannot be blank")
	form.CheckField(validator.MaxChars(form.Title, 100), "title", "This field cannot be more than 100 characters long")
	form.CheckField(validator.NotBlank(form.Content), "content", "This field cannot be blank")
	form.CheckField(validator.MaxChars(form.Content, 40000), "content", "This field cannot be more than 40000 characters long")
	form.CheckField(validator.PermittedValue(form.Expires, 365, 7, 1), "expires", "This field must be equal to 1, 7 or 365")

	if !form.Valid() {
		data := app.newTemplateData(r)
		data.Form = form
		app.render(w, r, http.StatusOK, "snippetCreate.tmpl", data)
		return
	}

	id, err := app.snippets.Insert(form.Title, form.Content, form.Expires)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	// Flash message.
	app.sessionManager.Put(r.Context(), "flash", "Snippet successfully created!")

	// Redirect if snippet insert was successful.
	http.Redirect(w, r, fmt.Sprintf("/snippet/view/%d", id), http.StatusSeeOther)
}

// snippetLatest() route handler for showing latest snippets.
func (app *application) snippetLatest(w http.ResponseWriter, r *http.Request) {
	snippets, err := app.snippets.Latest()
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	data := app.newTemplateData(r)
	data.Snippets = snippets

	app.render(w, r, http.StatusOK, "snippetLatest.tmpl", data)
}
