package main

import (
	"fmt"
	"forum/config"
	"forum/controllers"
	"forum/routes"
	"net/http"
	"os"
	// "github.com/mattn/go-sqlite3"
)

func init() {
	fmt.Println("from init")
	var err error

	controllers.DB, err = config.GetDB()
	if err != nil {
		fmt.Println("connection database Error")
		os.Exit(0)
	}

	// req:=`CREATE TABLE IF NOT EXISTS Session (
	// 	sessionId varchar(250) unique,
	// 	email		varchar(250),
	// 	datefin		TIMESTAMP
	// )`
	// result,erss:=controllers.DB.Exec(req)
	// if erss != nil {
	// 	fmt.Println("connection database Error")
	// 	os.Exit(0)
	// }
	// fmt.Println(result)
	// fmt.Println(erss)
}

var PORT = ":8080"

func main() {
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	routes.Route()
	fmt.Println("Listening in http://localhost" + PORT)

	http.ListenAndServe(PORT, nil)
	
	defer controllers.DB.Close()

	

}
