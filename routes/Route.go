package routes

import (
	"forum/controllers"
	"forum/middlewares"
	"net/http"
)

func Route() {
	
	http.HandleFunc("/login",  middlewares.Ispath(middlewares.IsAuth(controllers.LoginUser),"/login"))
	http.HandleFunc("/logout",  middlewares.Ispath(middlewares.Log(controllers.Logout),"/logout"))
	http.HandleFunc("/register", middlewares.Ispath(middlewares.IsAuth(controllers.RegisterUser),"/register"))
	http.HandleFunc("/post", middlewares.Ispath(middlewares.Log(controllers.Posts),"/post" ))
	http.HandleFunc("/appreciation", middlewares.Ispath(middlewares.Log(controllers.Appreciation),"/appreciation" ))
	http.HandleFunc("/comment_like", middlewares.Ispath(middlewares.Log(controllers.AppreciationComment),"/comment_like" ))
	http.HandleFunc("/post/", controllers.Post)
	http.HandleFunc("/filter-categorie", middlewares.Ispath(controllers.CatFilter,"/filter-categorie"))
	http.HandleFunc("/liked", middlewares.Ispath(middlewares.Log(controllers.LikedPosts),"/liked"))
	http.HandleFunc("/created",middlewares.Ispath( middlewares.Log(controllers.CreatedPosts),"/created"))
	http.HandleFunc("/comment-register",  middlewares.Ispath(middlewares.Log(controllers.CommentRegister),"/comment-register")) 
	http.HandleFunc("/", middlewares.Ispath(controllers.Home,"/"))

}
