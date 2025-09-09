package main

import (
	"time"
)

type Student struct {
	IdStudent  string    `bson:"idstudent" json:"idstudent"`
	FirstName  string    `bson:"fname" json:"fname"`
	SecondName string    `bson:"sname" json:"sname"`
	CreatedAt  time.Time `bson:"createdat" json:"createdat"`
	UpdatedAt  time.Time `bson:"updatedat" json:"updatedat"`
	Active     int       `bson:"active" json:"active"`
}

type Course struct {
	IdStudent string    `bson:"idstudent" json:"idstudent"`
	Course    string    `bson:"course" json:"course"`
	IdCourse  string    `bson:"idcourse" json:"idcourse"`
	CreatedAt time.Time `bson:"createdat" json:"createdat"`
	UpdatedAt time.Time `bson:"updatedat" json:"updatedat"`
	Active    int       `bson:"active" json:"active"`
}
