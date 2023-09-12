package controllers

import (
	helper "forum/helpers"
	"net/http"
	"time"
)

func CatFilter(w http.ResponseWriter, r *http.Request) {
	ok := helper.Getmethode(r, "get")
	cat := r.URL.Query().Get("categorie")
	if ok {
		cookie := http.Cookie{
			Name:     "cat",
			Value:    cat,
			Expires:  time.Now().Add(time.Hour * 24 * 3),
			Path:     "/",
		}
		http.SetCookie(w, &cookie)
		http.Redirect(w, r, "/", 302)
		return
	}
	helper.ErrorPage(w, 500)
}
