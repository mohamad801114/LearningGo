package main

import "time"

type User struct {
	ID             int64     `json:"id"`
	Name           string    `json:"name"`
	Email          string    `json:"email"`
	HashedPassword string    `json:"-"`
	Created_At     time.Time `json:"created_at"`
	Profile        Profile   `json:"profile"`
}

type Profile struct {
	User_Id    int       `json:"user_id"`
	Avatar     string    `json:"avatar"`
	Created_At time.Time `json:"created"`
}
