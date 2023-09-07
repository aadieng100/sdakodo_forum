package routes

import (
	"forum/controllers"
	"forum/middlewares"
	"net/http"
)

func Route() {

	http.HandleFunc("/login", middlewares.Ispath(middlewares.IsAuth(controllers.LoginUser), "/login"))
	http.HandleFunc("/logout", middlewares.Ispath(middlewares.Log(controllers.Logout), "/logout"))
	http.HandleFunc("/register", middlewares.Ispath(middlewares.IsAuth(controllers.RegisterUser), "/register"))
	http.HandleFunc("/post", middlewares.Ispath(middlewares.Log(controllers.Posts), "/post"))
	http.HandleFunc("/post/", (controllers.Commenteeds))
	http.HandleFunc("/", middlewares.Ispath(controllers.Home, "/"))

}
