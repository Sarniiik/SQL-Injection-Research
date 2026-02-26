package model

import "time"

type (
	User struct {
		ID        int       `json:"id"`
		Name      string    `json:"name"`
		Address   string    `json:"address"`
		Birthdate time.Time `json:"birthdate"`
		IDNum     string    `json:"idnum"`
	}
)
