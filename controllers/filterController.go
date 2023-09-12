package controllers

import (
	helper "forum/helpers"
	"forum/models"
	"net/http"
)

func LikedPosts(w http.ResponseWriter, r *http.Request) {

	isAuth, email := helper.Auth(DB, r)
	user := models.User{}
	var err error
	if isAuth {
		err = user.GetOneUser(DB, email)
	}
	if err != nil {
		helper.ErrorPage(w, 500)
		return
	}

	query := `SELECT COUNT(id) FROM "Appreciation" WHERE  like=1 AND "Use_id"=?`

	pagination, metadata, err := helper.SetPagination(DB, r, user, query)
	if err != nil {
		helper.ErrorPage(w, 500)
		return
	}
	userData, err := helper.GetData(r,DB, user.GetLikedPosts, pagination, w, isAuth, metadata, user)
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

func CreatedPosts(w http.ResponseWriter, r *http.Request) {
	isAuth, email := helper.Auth(DB, r)
	user := models.User{}
	var err error
	if isAuth {
		err = user.GetOneUser(DB, email)
	}
	if err != nil {
		helper.ErrorPage(w, 500)
		return
	}

	query := `SELECT COUNT(id) FROM Post WHERE "Use_id"=?`

	pagination, metadata, err := helper.SetPagination(DB, r, user, query)
	if err != nil {
		helper.ErrorPage(w, 500)
		return
	}
	userData, err := helper.GetData(r,DB, user.GetUserPosts, pagination, w, isAuth, metadata, user)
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
