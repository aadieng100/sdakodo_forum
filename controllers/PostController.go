package controllers

import (
	"fmt"
	helper "forum/helpers"
	"forum/models"
	"html"
	"net/http"
	"strconv"
)

func Posts(w http.ResponseWriter, r *http.Request) {
	
	ok, ErrorPage := helper.CheckRequest(r, "/post", "post")
	if !ok {
		helper.ErrorPage(w, ErrorPage)
		return
	}
	errf:=r.ParseForm()
	if errf!=nil{
		helper.ErrorPage(w, 500)
		return
	}
	PostTitle := html.EscapeString(r.FormValue("title"))
	cat ,errconv:= strconv.Atoi( r.FormValue("cat"))
	content := html.EscapeString(r.FormValue("content"))
	user_id,errtu := strconv.Atoi(r.FormValue("user_id"))
	post:=models.Post{}
	var erri error
	if errconv==nil && errtu==nil{
		erri=post.InsertPost(DB,PostTitle,content,user_id,cat)
	}
	
	if erri!=nil || errconv !=nil|| errtu!=nil  {
		fmt.Println(erri)
		fmt.Println(errconv)
		fmt.Println(errtu)
		helper.ErrorPage(w, 404)
		return
	}
	http.Redirect(w,r,"/",302)
}
