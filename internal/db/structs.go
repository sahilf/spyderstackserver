package db

import "time"

type User struct {
	Name             string    `json:"name"`
	Email            string    `json:"email"`
	CreatedTimeStamp time.Time `json:"createdTimeStamp"`
}
