package controllers

import (
	"fmt"
	helper "forum/helpers"
	"forum/models"
	"html"
	"net/http"
	"regexp"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

var Error string

var user = models.User{}

func RegisterUser(w http.ResponseWriter, r *http.Request) {
	Data := struct {
		Error string
		User  models.User
		IsAuth bool
	}{
		Error: Error,
		User:  user,
		IsAuth: false,
	}
	if strings.ToLower(r.Method) == "get" {
		// fmt.Println("Acces Register")

		err := helper.RenderTemplateWithLoyout(w, "pages/register", Data)
		if err != nil {
			helper.ErrorPage(w, 404)
			fmt.Println(err)
			return
		}
	} else if strings.ToLower(r.Method) == "post" {
		erf := r.ParseForm()
		if erf != nil {
			helper.ErrorPage(w, 500)
		}
		user.FirthName = html.EscapeString(r.FormValue("firthname"))
		user.LastName = html.EscapeString(r.FormValue("lastname"))
		user.Email = html.EscapeString(r.FormValue("email"))
		user.Password = html.EscapeString(r.FormValue("password"))
		repeatpassword := html.EscapeString(r.FormValue("repeatpassword"))
		user.Username = html.EscapeString(r.FormValue("username"))

		emailRegex := regexp.MustCompile(`/w+@/w+./w`)
		ismail := emailRegex.MatchString(user.Email)
		if ismail {
			Error = "bad format of email"
			http.Redirect(w, r, "/register", 302)
			return
		}
		if user.Password != repeatpassword {
			Error = "Passwords doesn't match"
			http.Redirect(w, r, "/register", 302)
			return
		} else {
			haspassword, erft := bcrypt.GenerateFromPassword([]byte(user.Password), 5)
			user.Password = string(haspassword)
			err := user.InsertData(DB, user.LastName, "", user.Email, user.FirthName, user.Password, user.Username)
			if err != nil || erft != nil {
				if strings.HasPrefix(err.Error(), "UNIQUE constraint failed:") {
					Error = "Email already existe"
					http.Redirect(w, r, "/register", 302)
					return
				} else {
					fmt.Println(err)
					helper.ErrorPage(w, 500)
					return
				}
			}
			user = models.User{}
			Error=""
			http.Redirect(w, r, "/login", 302)
			return
		}

	}
}
