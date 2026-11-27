package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/golangcollege/sessions"
	_ "github.com/mattn/go-sqlite3"
)

type application struct {
	errorLog   *log.Logger
	infoLog    *log.Logger
	UserRepo   UserRepositry
	PostRepo   PostRepository
	tp         *TemplateRenderer
	publicPath string
	session    *sessions.Session
}

func main() {
	db, err := connectToDatabase("user_database.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	session := sessions.New([]byte("u46IpCV9y5Vlur8YvOxxxDJEhgOY8m9JVE4"))
	session.Lifetime = 24 * time.Hour
	session.Secure = true
	session.SameSite = http.SameSiteLaxMode
	app := &application{
		errorLog:   log.New(os.Stderr, "ERROR\t", log.LstdFlags|log.Lmicroseconds|log.Llongfile|log.Ltime),
		infoLog:    log.New(os.Stdout, "INFO\t", log.LstdFlags|log.Ltime),
		UserRepo:   NewSqlUserRepository(db),
		PostRepo:   NewSqlPostRepository(db),
		publicPath: "./section12/public",
		session:    session,
	}
	app.tp = NewTemplateRenderer(true, "./Section12/templates")
	log.Println("Starting server on port 8080")
	if err := app.Serve(); err != nil {
		log.Fatal(err)
	}
}

func connectToDatabase(name string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", name)
	if err != nil {
		return nil, err
	}
	err2 := db.Ping()
	if err2 != nil {
		return nil, err2
	}
	return db, nil
}
