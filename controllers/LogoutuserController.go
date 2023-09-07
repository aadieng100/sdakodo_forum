package controllers

import (
	helper "forum/helpers"
	"net/http"
)

func Logout(w http.ResponseWriter, r *http.Request) {
	ok, ErrorPage := helper.CheckRequest(r, "/logout", "get")
	if !ok {
		helper.ErrorPage(w, ErrorPage)
		return
	}
	sess, err := r.Cookie("sessionid")

	errdelete := helper.DeleteSessio(DB, sess.Value)
	if err != nil || errdelete != nil {
		helper.ErrorPage(w, 500)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: sess.Name,
		Path: sess.Path,
		Value: "",
	})
	http.Redirect(w,r,"/",302)
}
