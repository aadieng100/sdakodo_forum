package models

import (
	"database/sql"
	"fmt"
	"strings"
)

type User struct {
	Id        int
	LastName  string
	FirthName string
	Password  string
	Image     string
	Username  string
	Email     string
}

var Table = "User"

func (us *User) InsertData(db *sql.DB, data ...string) error {
	req := fmt.Sprintf("INSERT INTO %s (lastName, image, email, firthName, password, username) VALUES('%s')", Table, strings.Join(data, "','"))
	dat, err := db.Prepare(req)
	if err!=nil{
		return nil
	}
	result,er:=dat.Exec()
	fmt.Println(result)
	return er
}

func (UserOne *User) GetOneUser(db *sql.DB, email string) error {
	req :=`SELECT id,email,lastName,firthName, password,username from `+Table+` Where email=?;`
	row, err := db.Query(req,email)
	if err != nil {
		return err
	}
	for row.Next() {
		row.Scan(&UserOne.Id, &UserOne.Email, &UserOne.FirthName, &UserOne.LastName, &UserOne.Password, &UserOne.Username)
	}
	errr := row.Err()
	return errr
}

func SelectOneData(db *sql.DB) (User, error) {
	return User{}, nil
}

func UpdateOne(db *sql.DB) (User, error) {
	return User{}, nil
}

func DeleteOne(db *sql.DB) (User, error) {
	return User{}, nil
}
