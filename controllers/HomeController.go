package controllers

import (
	"database/sql"
	helper "forum/helpers"
	"forum/models"
	"net/http"
)

type UserData struct {
	Datas    interface{}
	IsAuth   bool
	Cats     []models.Category
	Pagin    models.Metadata
	User     models.User
	Comments []models.Comment
	ErrorLog string
}

var DB *sql.DB

// w http.ResponseWriter, r *http.Request

type Data struct {
	Posts []models.Post
	Meta  models.Metadata
}

func Home(w http.ResponseWriter, r *http.Request) {
	// check if user is authencificated
	isAuth, email := helper.Auth(DB, r)
	user := models.User{}
	var erruser error
	if isAuth {
		if erruser = user.GetOneUser(DB, email); erruser != nil {
			helper.ErrorPage(w, 500)
			return
		}
	}
	query := `SELECT COUNT(id) OVER() FROM Post`
	pagination, metadata, err := helper.SetPagination(DB, r, user, query)
	if err != nil {
		helper.ErrorPage(w, 500)
		return
	}
	var post models.Post
	userData, err := helper.GetData(r,DB, post.GetAllPosts, pagination, w, isAuth, metadata, user)

	if err != nil {
		helper.ErrorPage(w, 500)
		return
	}
	errt := helper.RenderTemplateWithLoyout(w, "pages/home", userData)
	if errt != nil {
		helper.ErrorPage(w, 404)
		return
	}
}
