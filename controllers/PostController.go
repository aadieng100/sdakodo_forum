package controllers

import (
	helper "forum/helpers"
	"forum/models"
	"net/http"
	"strings"
)

// func Posts(w http.ResponseWriter, r *http.Request) {
// 	// Posts:=models.Post{}
// 	// fmt.Println(Posts.GetAllPost(DB))
// }

// w http.ResponseWriter, r *http.Request
func Posteds(w http.ResponseWriter, r *http.Request) {

	if strings.ToLower(r.Method) == "post" {
		erf := r.ParseForm()
		if erf != nil {

			return
		}
		posts := models.Post{}
		posts.RegisterPost(DB, w, r)
		err := posts.InsertDataToPost(DB, posts.Category_id, posts.User_id, posts.Date, posts.Title, posts.Content, posts.Image)

		if err != nil {
			helper.ErrorPage(w, 500)
			return
		}
	}
}
