package controllers

import (
	"fmt"
	helper "forum/helpers"
	"forum/models"
	"html"
	"net/http"
	"strconv"
	"strings"
)

func Posts(w http.ResponseWriter, r *http.Request) {

	ok, ErrorPage := helper.CheckRequest(r, "/post", "post")
	if !ok {
		helper.ErrorPage(w, ErrorPage)
		return
	}
	errf := r.ParseForm()
	if errf != nil {
		helper.ErrorPage(w, 500)
		return
	}
	PostTitle := html.EscapeString(r.FormValue("title"))
	cat := r.PostForm["cat"]
	content := html.EscapeString(r.FormValue("content"))
	user_id, errtu := strconv.Atoi(r.FormValue("user_id"))
	post := models.Post{}
	catids, errrr := helper.ParseCatId(cat)
	var erri error
	if errrr == nil && errtu == nil {
		erri = post.InsertPost(DB, PostTitle, content, user_id, catids)
	}

	if erri != nil || errrr != nil || errtu != nil {
		fmt.Println(erri)
		fmt.Println(errrr)
		fmt.Println(errtu)
		helper.ErrorPage(w, 404)
		return
	}
	http.Redirect(w, r, "/", 302)
}

func Post(w http.ResponseWriter, r *http.Request) {
	ok := helper.Getmethode(r, "get")
	if !ok {
		helper.ErrorPage(w, 405)
		return
	}
	okk, id := helper.PArseUlr(r, "post")
	if okk {
		post := models.Post{}
		comments := models.Comment{}
		OnePost, errPos := post.GetOnPostComment(DB, id)
		AllComment, errcom := comments.GetComments(DB, id)
		var erruser error
		isAuth, email := helper.Auth(DB, r)
		user := models.User{}
		if isAuth {
			erruser = user.GetOneUser(DB, email)
		}

		Data := UserData{Datas: OnePost, IsAuth: isAuth, User: user, Comments: AllComment}
		// fmt.Println(Data.Comments)
		if errPos != nil || errcom != nil || erruser != nil {
			helper.ErrorPage(w, 500)
			return
		}

		/***********************Path**Post**update**************************/
		Path := strings.Split(r.URL.String(), "/")
		numurl, er := strconv.Atoi(Path[len(Path)-1])
		if er != nil {
			helper.ErrorPage(w, 404)
			return
		}

		numPost, error := models.CountPost(DB)
		if error != nil {
			helper.ErrorPage(w, 500)
			return
		}

		if numurl <= 0 || numurl > numPost {
			helper.ErrorPage(w, 400)
			return
		}

		/***********************Path**Post**update**end************************/
		errt := helper.RenderTemplateWithLoyout(w, "/pages/comment", Data)
		if errt != nil {
			fmt.Println(errt)
			helper.ErrorPage(w, 400)
		}
		return
	}
	helper.ErrorPage(w, 404)
}
