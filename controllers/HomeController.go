package controllers

import (
	"database/sql"
	helper "forum/helpers"
	"forum/models"

	"net/http"
	"strconv"
	"strings"
)

type UserDatas struct {
	Datas  interface{}
	IsAuth bool
}

var DB *sql.DB

// w http.ResponseWriter, r *http.Request
func Home(w http.ResponseWriter, r *http.Request) {
	pageParam := r.URL.Query().Get("page")
	if pageParam == "" {
		pageParam = "1"
	}
	var err error
	models.ActualPage, err = strconv.Atoi(pageParam)
	if err != nil || models.ActualPage <= 0 {
		models.ActualPage = 1
	}
	pagination := models.Pagination{
		PageSize: 2,
		Page:     models.ActualPage,
	}
	totalRecords := models.GetTotalRecords(DB)

	metadata := models.GetMetadata(totalRecords, pagination.Page, pagination.PageSize)

	if pagination.Page > metadata.LastPage {
		pagination.Page = metadata.LastPage
		metadata.CurrentPage = pagination.Page
	}
	Posts := models.Post{}
	errs, datas := Posts.GetAllPost(DB, pagination)
	UserData := UserDatas{Datas: datas, IsAuth: helper.Auth(DB, r)}
	if errs != nil {

		helper.ErrorPage(w, 500)
		return
	}
	if r.Method == "GET" {
		errt := helper.RenderTemplateWithLoyout(w, "pages/home", UserData)
		if errt != nil {

			helper.ErrorPage(w, 404)

			return
		}

	} else if strings.ToLower(r.Method) == "post" {
		Posteds(w, r)
		Posts := models.Post{}
		errs, datas = Posts.GetAllPost(DB, pagination)
		UserData := UserDatas{Datas: datas, IsAuth: helper.Auth(DB, r)}
		if errs != nil {

			helper.ErrorPage(w, 500)
			return
		}

		errt := helper.RenderTemplateWithLoyout(w, "pages/home", UserData)
		if errt != nil {

			helper.ErrorPage(w, 404)

			return
		}

	}

}

// models.Test(DB)
// 	pageParam := r.URL.Query().Get("page")
// 	if pageParam == "" {
// 		pageParam = "1"
// 	}
// 	var err error
// 	models.ActualPage, err = strconv.Atoi(pageParam)
// 	if err != nil || models.ActualPage <= 0 {
// 		models.ActualPage = 1
// 	}
// 	pagination := models.Pagination{
// 		PageSize: 2,
// 		Page:     models.ActualPage,
// 	}
// 	totalRecords := models.GetTotalRecords(DB)

// 	metadata := models.GetMetadata(totalRecords, pagination.Page, pagination.PageSize)

// 	if pagination.Page > metadata.LastPage {
// 		pagination.Page = metadata.LastPage
// 		metadata.CurrentPage = pagination.Page
// 	}

// 	posts, err := models.GetPosts(DB, pagination)
// 	if err != nil {
// 		fmt.Println(err)
// 		return
// 	}

// 	metadata.Posts = posts
// 	err = helper.RenderTemplate(w, "pages/home", metadata)
// 	if err != nil {
// 		helper.ErrorPage(w, 404)
// 		fmt.Println(err)
// 		return
// 	}
