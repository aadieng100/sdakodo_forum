package models

// import (
// 	"database/sql"
// 	"fmt"

// 	"errors"
// )

// func InsertData(table string, enties *interface{}, db *sql.DB, data ...string) error {

// 	return errors.New("")
// }

// func SelectAllData(table string, enties *[]interface{}, db *sql.DB) ([]User, error) {
// 	Request := fmt.Sprintf("SELECT * FROM %s",table)
// 	row,err := db.Query(Request)
// 	if err!=nil{
// 		return []User{},err
// 	}

// 	// users:=[]User{}
// 	for row.Next(){
// 		user:=interface{}
// 		row.Scan(user)
// 		users = append(users, user)
// 	}
// 	errr:=row.Err()
// 	return users,errr
// }

// // func SelectOneData(table string, enties *interface{}, db *sql.DB) (User, error) {

// // }

// // func UpdateOne(table string, enties *interface{}, db *sql.DB) (User, error) {

// // }
// // func DeleteOne(table string, enties *interface{}, db *sql.DB) (User, error) {

// // }
