package main

import (
	"context"
	"database/sql"
	"errors"
	"log"

	"golang.org/x/crypto/bcrypt"
)

type UserRepositry interface {
	GetUsers() ([]User, error)
	CreateUser(name, email, hashedPassword, avatar string) (int64, *FormErrors)
	GetUserByEmail(email string) (*User, error)
	Authenticate(username, password string) (int64, *FormErrors)
}

type SqlUserRepository struct {
	db *sql.DB
}

func NewSqlUserRepository(db *sql.DB) *SqlUserRepository {
	return &SqlUserRepository{db: db}
}

func (r *SqlUserRepository) GetUsers() ([]User, error) {
	ctx := context.Background()
	stmt, err := r.db.PrepareContext(ctx, `SELECT id, name, email, hashed_password, created_at , profile FROM users`)
	if err != nil {
		return []User{}, err
	}
	defer func() {
		if err := stmt.Close(); err != nil {
			log.Fatal(err)
		}
	}()
	rows, err := stmt.QueryContext(ctx)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := rows.Close(); err != nil {
			log.Fatal(err)
		}
	}()
	var Users []User
	for rows.Next() {
		var tempUser User
		if err := rows.Scan(&tempUser.ID, &tempUser.Name, &tempUser.Email,
			&tempUser.HashedPassword, &tempUser.Created_At, &tempUser.Profile); err != nil {
			return nil, err
		}
		Users = append(Users, tempUser)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return Users, nil
}

func (r *SqlUserRepository) CreateUser(name, email, password, avatar string) (int64, *FormErrors) {
	ctx := context.Background()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, nil
	}
	defer func() {
		if err := tx.Rollback(); err != nil && !errors.Is(err, sql.ErrTxDone) {
			log.Println("rollback error:", err)
		}
	}()

	stmt, err := tx.PrepareContext(ctx, `INSERT INTO users (name, email, hashed_password) VALUES (?, ?, ?)`)
	if err != nil {
		return 0, &FormErrors{
			Message: map[string][]string{
				"error": []string{err.Error()},
			},
			ErrorCodes: []int{UnSupportedError},
		}
	}
	defer func() {
		err := stmt.Close()
		if err != nil {
			log.Fatal(err)
		}
	}()

	hp, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return 0, &FormErrors{
			Message: map[string][]string{
				"error": []string{err.Error()},
			},
			ErrorCodes: []int{UnSupportedError},
		}
	}

	result, err := stmt.ExecContext(ctx, name, email, string(hp))
	if err != nil {
		return 0, &FormErrors{
			Message: map[string][]string{
				"error": []string{err.Error()},
			},
			ErrorCodes: []int{UnSupportedError},
		}
	}

	userId, err := result.LastInsertId()
	if err != nil {
		return 0, &FormErrors{
			Message: map[string][]string{
				"error": []string{err.Error()},
			},
			ErrorCodes: []int{UnSupportedError},
		}
	}
	profileStm, err := tx.PrepareContext(ctx, `INSERT INTO profile (user_id, avatar) VALUES (?, ?)`)
	if err != nil {
		return 0, &FormErrors{
			Message: map[string][]string{
				"error": []string{err.Error()},
			},
			ErrorCodes: []int{UnSupportedError},
		}
	}
	defer func() {
		err := profileStm.Close()
		if err != nil {
			log.Fatal(err)
		}
	}()
	_, err = profileStm.Exec(userId, avatar)
	if err != nil {
		return 0, &FormErrors{
			Message: map[string][]string{
				"error": []string{err.Error()},
			},
			ErrorCodes: []int{UnSupportedError},
		}
	}
	err = tx.Commit()
	if err != nil {
		return 0, &FormErrors{
			Message: map[string][]string{
				"error": []string{err.Error()},
			},
			ErrorCodes: []int{UnSupportedError},
		}
	}
	return userId, nil
}

func (r *SqlUserRepository) GetUserByEmail(email string) (*User, error) {
	ctx := context.Background()

	stmt, err := r.db.PrepareContext(ctx, `SELECT u.id, u.name , u.email , u.hashed_password , u.created_at , p.avatar , p.user_id FROM users u
	            INNER JOIN profile p ON u.id = p.user_id WHERE u.email = ?`)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := stmt.Close(); err != nil {
			log.Fatal(err)
		}
	}()
	row := stmt.QueryRowContext(ctx, email)
	var User User
	err = row.Scan(&User.ID, &User.Name, &User.Email, &User.HashedPassword, &User.Created_At, &User.Profile.Avatar, &User.Profile.User_Id)
	if err != nil {
		return nil, err
	}
	return &User, nil
}

func (r *SqlUserRepository) Authenticate(username, password string) (int64, *FormErrors) {
	formErrorTemp := MakeNewError()
	user, err := r.GetUserByEmail(username)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			formErrorTemp.Add("email", "Email does not exist", EmailDoesNotExist)
			return 0, formErrorTemp
		}
		formErrorTemp.Add("email", err.Error(), UnSupportedError)
		return 0, formErrorTemp
	}
	err = bcrypt.CompareHashAndPassword([]byte(user.HashedPassword), []byte(password))
	if err != nil {
		formErrorTemp.Add("password", "password is not correct", PasswordMismatch)
		return 0, formErrorTemp
	}
	return user.ID, formErrorTemp
}