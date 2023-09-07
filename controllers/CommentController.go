package controllers

import (
	"fmt"
	helper "forum/helpers"
	"forum/models"
	"net/http"
	"strings"
)

func Commenteeds(w http.ResponseWriter, r *http.Request) {
	Data := models.Comment{}

	a := r.URL.String()
	s := strings.Split(a, "/")

	//Id, err := strconv.Atoi(s[len(s)-1])

	if r.URL.Path != "/post/"+s[len(s)-1] {

		helper.ErrorPage(w, 404)
		return
	}

	if r.Method == "GET" {
		errt := helper.RenderTemplateWithLoyout(w, "pages/comment", Data)
		if errt != nil {
			fmt.Println("er")
			helper.ErrorPage(w, 404)
			return
		}

	} else if strings.ToLower(r.Method) == "post" {
		fmt.Println(r.FormValue("content"), "VALEUR")
		erf := r.ParseForm()
		if erf != nil {
			return
		}
		comments := models.Comment{}
		fmt.Println("POST METHOD")
		comments.RegisterComment(DB, w, r)

		errt := helper.RenderTemplateWithLoyout(w, "pages/comment", Data)

		if errt != nil {
			helper.ErrorPage(w, 404)
			return
		}
	}
}
