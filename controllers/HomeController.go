package controllers

import (
	"database/sql"
	"fmt"
	helper "forum/helpers"
	"forum/models"
	"net/http"
	"strconv"
)

type UserData struct {
	Datas  interface{}
	IsAuth bool
	Cats	[]models.Category
	Pagin 	models.Metadata
	User	models.User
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
		PageSize: 3,
		Page:     models.ActualPage,
	}
	totalRecords := models.GetTotalRecords(DB)

	metadata := models.GetMetadata(totalRecords, pagination.Page, pagination.PageSize)

	
	if pagination.Page > metadata.LastPage {
		pagination.Page = metadata.LastPage
		metadata.CurrentPage = pagination.Page
	}
	Posts := models.Post{}
	errs, datas := Posts.GetAllPost(DB,pagination)
	Cat:=models.Category{}
	Cats,errc:=Cat.GetCategory(DB)
	var erruser error
	isAuth, email:=helper.Auth(DB, r)
	user:=models.User{}
	if isAuth{
		erruser=user.GetOneUser(DB,email)

	}
	if errs != nil || errc!=nil || erruser!=nil{
		fmt.Println(errs)
		helper.ErrorPage(w, 500)
		return
	}
	
	UserData := UserData{Datas: datas, IsAuth:isAuth ,Cats: Cats,Pagin: metadata,User: user}

	errt := helper.RenderTemplate(w, "pages/home", UserData)
	if errt != nil {
		fmt.Println("main")
		helper.ErrorPage(w, 404)
		fmt.Println(errt)
		return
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
