package model

import "time"

type Person struct {
    ID        int       `db:"id" json:"id"`
    FirstName string    `db:"first_name" json:"first_name"`
    LastName  string    `db:"last_name" json:"last_name"`
    Address   string    `db:"address" json:"address"`
    BirthDate time.Time `db:"birth_date" json:"birth_date"`
}
