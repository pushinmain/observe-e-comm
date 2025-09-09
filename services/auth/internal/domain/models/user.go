package models

import "time"

type User struct {
	ID        int64
	Firstname string
	Lastname  string
	Email     string
	PassHash  []byte
	CreatedAt time.Time
}
