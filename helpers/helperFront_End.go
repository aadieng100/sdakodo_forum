package helper

import (
	"html/template"
	"net/http"
	"strconv"
)

func RenderTemplate(w http.ResponseWriter, s string, Data interface{}) error {
	page, err := template.ParseFiles("views/" + s + ".html")
	if err != nil {
		return err
	}

	return page.Execute(w, Data)
}
func RenderTemplateWithLoyout(w http.ResponseWriter, s string, Data interface{}) error {
	w.WriteHeader(200)
	page, err := template.ParseFiles("views/pages/modal.html", "views/layout/index.layout.html", "views/"+s+".html")
	if err != nil {
		return err
	}

	return page.ExecuteTemplate(w, "layout", Data)
}

func ErrorPage(w http.ResponseWriter, i int) error {
	DataError := struct {
		Code    string
		Message string
	}{
		Code:    strconv.Itoa(i),
		Message: http.StatusText(i),
	}
	page, err := template.ParseFiles("views/error/Errorpage.html")
	if err != nil {
		return err
	}
	w.WriteHeader(i)
	return page.Execute(w, DataError)
}

// ******************* VERIF IF THE STRING IS AN INT*****************************************************
func IsInt(s string) bool {
	for _, v := range s {
		if v < '0' || v > '9' {
			return false
		}
	}
	return true
}
