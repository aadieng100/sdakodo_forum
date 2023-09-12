package controllers

import (
	"fmt"
	helper "forum/helpers"
	"forum/models"
	"net/http"
	"strconv"
)

func CommentRegister(w http.ResponseWriter, r *http.Request) {
	_,email:=helper.Auth(DB, r)
	user:=models.User{}
	erru:=user.GetOneUser(DB,email)
	errf:=r.ParseForm()
	if errf!=nil || erru!=nil{
		helper.ErrorPage(w,500)
		return
	} 
	comment:=r.FormValue("comment")
	post_id,errconv:= strconv.Atoi(r.FormValue("post_id"))
	if errconv!=nil{
		fmt.Println(errconv)
		helper.ErrorPage(w,404)
		return
	}
	com:= models.Comment{}
	errinsert:=com.InsertComments(DB,post_id,user.Id,comment)
	if errinsert!=nil{
		fmt.Println(errinsert)
		helper.ErrorPage(w,500)
		return
	}
	http.Redirect(w,r,"post/"+strconv.Itoa(post_id),302)
}
