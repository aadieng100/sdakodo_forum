package middlewares

import (
	"forum/controllers"
	helper "forum/helpers"
	"net/http"
	"strings"
)

func CheckRequest(r *http.Request, path, methode string) (bool, int) {
	if strings.ToLower(r.Method) == methode && r.URL.Path == path {
		return true, 0
	} else if !Getmethode(r, methode) {
		return false, 405
	} else {
		return false, 404
	}
}

func Getmethode(r *http.Request, methode string) bool {
	if strings.ToLower(r.Method) != methode {
		return false
	}
	return true
}

func Log(next http.HandlerFunc) http.HandlerFunc {
	fn := func(w http.ResponseWriter, r *http.Request) {
		if is, _ := helper.Auth(controllers.DB, r); is {
			next.ServeHTTP(w, r)
		} else {
			http.Redirect(w, r, "/login", 302)
		}
	}
	return http.HandlerFunc(fn)
}

func IsAuth(next http.HandlerFunc) http.HandlerFunc {
	fnt := func(w http.ResponseWriter, r *http.Request) {
		if is, _ := helper.Auth(controllers.DB, r); is {
			http.Redirect(w, r, "/", 302)
		} else {
			next.ServeHTTP(w, r)
		}
	}
	return http.HandlerFunc(fnt)
}

func Ispath(next http.HandlerFunc, path string) http.HandlerFunc {
	fnt := func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == path {
			next.ServeHTTP(w, r)
		} else {
			helper.ErrorPage(w, 404)
		}
	}
	return http.HandlerFunc(fnt)
}
