package main

import (
	"fmt"
	"net/http"
)

var htmlContent = `<!DOCTYPE html>
<html>
	<head>
		<title>%s</title>
	</head>
	<body>
	%s
	</body>
</html>`

type data struct {
	ErrType       []int
	Posts         []Post
	Metadata      Metadata
	PageNumbers   int
	Query         string
	OrderBy       string
	CurrentUser   *User
	CurrentUserID int
	Comments      []Comment
	Post          Post
}

const (
	loggedInUserKey = "logged_in_user"
)

func Makedata(ErrorCodes []int) *data {
	return &data{
		ErrorCodes,
		[]Post{},
		Metadata{},
		0,
		"",
		"",
		&User{},
		0,
		[]Comment{},
		Post{},
	}
}

func (app *application) home(w http.ResponseWriter, r *http.Request) {
	//homeContent := fmt.Sprintf(htmlContent, "Home Page", "<h1> Welcome to our website</h1>")
	//_, _ = w.Write([]byte(homeContent))
	app.render(w, "index.html", nil)
}

func (app *application) login(w http.ResponseWriter, r *http.Request) {
	if app.isAuthinticated(r) {
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
	if r.Method == "POST" {
		if err := r.ParseForm(); err != nil {
			http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
			return
		}
		form := NewForm(r.PostForm)
		form.Required("email", "password").MaxLength("password", 255).
			MaxLength("email", 256).
			MinLength("password", 6).
			MinLength("email", 3).
			Matches("email", EmailRx)

		if !form.Valid() {
			app.errorLog.Printf("Invalid form: %+v", form.Errors)
			tempData := Makedata(form.Errors.ErrorCodes)
			app.render(w, "login.html", tempData)
		}
		if form.Valid() {
			email := r.PostFormValue("email")
			password := r.PostFormValue("password")
			_, err := app.UserRepo.Authenticate(email, password)
			if len(err.ErrorCodes) != 0 && err != nil {
				app.errorLog.Printf("error is : %+v", err)
				tempData := Makedata(err.ErrorCodes)
				app.render(w, "login.html", tempData)
				return
			}
			app.session.Put(r, loggedInUserKey, email)
			http.Redirect(w, r, "/submit", http.StatusSeeOther)
			return
		}
	} else {
		app.render(w, "login.html", nil)
	}
}

func (app *application) register(w http.ResponseWriter, r *http.Request) {
	if app.isAuthinticated(r) {
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
	if r.Method == "POST" {
		if err := r.ParseForm(); err != nil {
			http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
			return
		}
		form := NewForm(r.PostForm)
		form.Required("email", "password", "name").MaxLength("password", 255).
			MaxLength("email", 256).
			MinLength("password", 6).
			MinLength("email", 3).
			MinLength("name", 3).
			PasswordConfirmCheck("password", "confirm_password").
			Matches("email", EmailRx)

		if !form.Valid() {
			app.errorLog.Printf("Invalid form: %+v", form.Errors)
			tempData := Makedata(form.Errors.ErrorCodes)
			app.render(w, "register.html", tempData)
		}
		if form.Valid() {
			email := r.PostFormValue("email")
			password := r.PostFormValue("password")
			name := r.PostFormValue("name")
			_, err := app.UserRepo.CreateUser(name, email, password, "")
			if err != nil && len(err.ErrorCodes) != 0 {
				app.errorLog.Printf("error is : %+v", err)
				tempData := Makedata(err.ErrorCodes)
				app.render(w, "register.html", tempData)
				return
			}
			http.Redirect(w, r, "/login", http.StatusSeeOther)
		}
	} else {
		app.render(w, "register.html", nil)
	}
}

func (app *application) about(w http.ResponseWriter, r *http.Request) {
	aboutContent := fmt.Sprintf(htmlContent, "about Page", "<h1> Welcome to our website</h1>")
	_, _ = w.Write([]byte(aboutContent))
}

func (app *application) contact(w http.ResponseWriter, r *http.Request) {
	app.infoLog.Printf("Session info : %s", app.session.GetString(r, "msg"))
	contactContent := fmt.Sprintf(htmlContent, "Contact Page", "<h1> Welcome to our website</h1>")
	_, _ = w.Write([]byte(contactContent))
}

func (app *application) submit(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		if err := r.ParseForm(); err != nil {
			http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
			return
		}
		form := NewForm(r.PostForm)
		form.Required("title", "url").
			MaxLength("title", 255).
			MaxLength("url", 256).
			MinLength("title", 6).
			MinLength("url", 3)
		if !form.Valid() {
			app.errorLog.Printf("Invalid form: %+v", form.Errors)
			app.render(w, "submit.html", nil)
			return
		}
		title := r.PostFormValue("title")
		url := r.PostFormValue("url")
		user := app.getUserFromContext(r.Context())
		id, err := app.PostRepo.CreatePost(title, url, int(user.ID))
		if err != nil {
			app.errorLog.Printf("error is : %+v", err)
			app.render(w, "submit.html", nil)
			return
		}
		app.infoLog.Printf("Post ID: %d", id)
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	app.render(w, "submit.html", nil)
}

func (app *application) postsView(w http.ResponseWriter, r *http.Request) {
	posts, metaData, err := app.PostRepo.GetAll(Filter{
		PageSize: app.readIntWithDefaultValue(r, "page_size", 10),
		Page:     app.readIntWithDefaultValue(r, "page", 1),
		OrderBy:  r.URL.Query().Get("order_by"),
		Query:    r.URL.Query().Get("q"),
	})
	if err != nil {
		app.errorLog.Printf("error is : %+v", err)
	}
	user := app.getUserFromContext(r.Context())
	app.render(w, "posts.html", &data{
		Posts:         posts,
		Metadata:      metaData,
		PageNumbers:   1,
		Query:         "",
		OrderBy:       "",
		CurrentUser:   user,
		CurrentUserID: int(user.ID),
	})
}

func (app *application) vote(w http.ResponseWriter, r *http.Request) {
	result := app.readIntWithDefaultValue(r, "post_id", 0)
	u := app.getUserFromContext(r.Context())
	err := app.PostRepo.AddVote(result, int(u.ID))
	if err != nil {
		app.errorLog.Printf("error is : %+v", err)
		http.Redirect(w, r, "/posts", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/posts", http.StatusSeeOther)
}

func (app *application) comments(w http.ResponseWriter, r *http.Request) {
	result := app.readIntWithDefaultValue(r, "post_id", 1)
	u := app.getUserFromContext(r.Context())
	dataFortemplate := Makedata([]int{})
	dataFortemplate.CurrentUser = u
	dataFortemplate.CurrentUserID = int(u.ID)
	post, err := app.PostRepo.GetById(result)
	if err != nil {
		app.errorLog.Printf("error is : %+v", err)
		http.Redirect(w, r, "/posts", http.StatusSeeOther)
	}
	comments, err := app.PostRepo.GetComments(result)
	if err != nil {
		app.errorLog.Printf("error is : %+v", err)
	}
	dataFortemplate.Comments = comments
	dataFortemplate.Post = *post
	dataFortemplate.CurrentUserID = int(u.ID)
	if r.Method == "POST" {
		newForm := NewForm(r.PostForm)
		newForm.Required("body").
			MinLength("body", 1).
			MaxLength("body", 256)
		if !newForm.Valid() {
			app.errorLog.Printf("Invalid form: %+v", newForm.Errors)
			http.Redirect(w, r, fmt.Sprintf("/comments?post_id=%d", result), http.StatusSeeOther)
			return
		}
		body := r.PostFormValue("body")
		_, err := app.PostRepo.AddComment(result, int(u.ID), body)
		if err != nil {
			app.errorLog.Printf("error is : %+v", err)
			http.Redirect(w, r, fmt.Sprintf("/comments?post_id=%d", result), http.StatusSeeOther)
			return
		}
		http.Redirect(w, r, fmt.Sprintf("/comments?post_id=%d", result), http.StatusSeeOther)
		return
	}
	app.render(w, "comments.html", dataFortemplate)
}

func (app *application) deleteComment(w http.ResponseWriter, r *http.Request) {
	postID := app.readIntWithDefaultValue(r, "post_id", -1)
	commentID := app.readIntWithDefaultValue(r, "comment_id", -1)
	u := app.getUserFromContext(r.Context())
	if postID == -1 {
		http.Redirect(w, r, fmt.Sprintf("/comments?post_id=%d", postID), http.StatusSeeOther)
		app.infoLog.Printf("Comment Not Found")
		return
	}
	if commentID == -1 {
		http.Redirect(w, r, fmt.Sprintf("/comments?post_id=%d", postID), http.StatusSeeOther)
		app.infoLog.Printf("Comment Not Found")
		return
	}
	err := app.PostRepo.DeleteComment(postID, int(u.ID), commentID)
	if err != nil {
		app.errorLog.Printf("error is : %+v", err)
		http.Redirect(w, r, fmt.Sprintf("/comments?post_id=%d", postID), http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/comments?post_id=%d", postID), http.StatusSeeOther)
}

func (app *application) editComment(w http.ResponseWriter, r *http.Request) {
	postID := app.readIntWithDefaultValue(r, "post_id", -1)
	commentID := app.readIntWithDefaultValue(r, "comment_id", -1)
	u := app.getUserFromContext(r.Context())
	if postID == -1 {
		http.Redirect(w, r, fmt.Sprintf("/comments?post_id=%d", postID), http.StatusSeeOther)
		app.infoLog.Printf("Comment Not Found")
		return
	}
	if commentID == -1 {
		http.Redirect(w, r, fmt.Sprintf("/comments?post_id=%d", postID), http.StatusSeeOther)
		app.infoLog.Printf("Comment Not Found")
		return
	}
	if r.Method == "POST" {
		newForm := NewForm(r.PostForm)
		newForm.Required("body").
			MinLength("body", 1).
			MaxLength("body", 256)
		if !newForm.Valid() {
			app.errorLog.Printf("Invalid form: %+v", newForm.Errors)
			http.Redirect(w, r, fmt.Sprintf("/comments?post_id=%d", postID), http.StatusSeeOther)
		}
		body := r.PostFormValue("body")
		err := app.PostRepo.EditComment(postID, int(u.ID), commentID, body)
		if err != nil {
			app.errorLog.Printf("error is : %+v", err)
			http.Redirect(w, r, fmt.Sprintf("/comments?post_id=%d", postID), http.StatusSeeOther)
			return
		}
		http.Redirect(w, r, fmt.Sprintf("/comments?post_id=%d", postID), http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/comments?post_id=%d", postID), http.StatusSeeOther)
}
