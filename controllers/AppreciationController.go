package controllers

import (
	"encoding/json"
	helper "forum/helpers"
	"forum/models"
	"net/http"
	"strconv"
)

func Appreciation(w http.ResponseWriter, r *http.Request) {
	ok, ErrorPage := helper.CheckRequest(r, "/appreciation", "post")
	is, _ := helper.Auth(DB, r)
	if ok && is {
		errform := r.ParseMultipartForm(34)
		if errform == nil {
			user_id, err1 := strconv.Atoi(r.PostFormValue("user_id"))
			post_id, err2 := strconv.Atoi(r.PostFormValue("post_id"))
			like, err3 := strconv.Atoi(r.PostFormValue("like"))
			dislike, err4 := strconv.Atoi(r.PostFormValue("dislike"))
			if !helper.FecthError([]error{err1, err2, err3, err4}) && like+dislike == 1 {
				apprec := models.ALlApprec{}
				err := apprec.AddAppreciation(DB, user_id, post_id, like, dislike)
				errGet := apprec.GetAppreciation(DB, post_id)

				response, errmarshal := json.Marshal(apprec)
				if err == nil || errGet == nil || errmarshal == nil {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusOK)
					w.Write(response)
					// fmt.Println(string(response))
					return
				}
			}
		}
		w.WriteHeader(500)
		w.Write([]byte(`{"error":"error lors de l'enregistrement"}`))
		return
	}
	w.WriteHeader(ErrorPage)
	w.Write([]byte(`{"error":"not alow"}`))
	return
}

func AppreciationComment(w http.ResponseWriter, r *http.Request) {

	ok, ErrorPage := helper.CheckRequest(r, "/comment_like", "post")
	is, _ := helper.Auth(DB, r)
	if ok && is {
		errform := r.ParseMultipartForm(34)
		if errform == nil {
			user_id, err1 := strconv.Atoi(r.PostFormValue("user_id"))
			com_id, err2 := strconv.Atoi(r.PostFormValue("com_id"))
			like, err3 := strconv.Atoi(r.PostFormValue("like"))
			dislike, err4 := strconv.Atoi(r.PostFormValue("dislike"))
			if !helper.FecthError([]error{err1, err2, err3, err4}) && like+dislike == 1 {
				apprec := models.ALlApprec{}
				err := apprec.AddAppreciationC(DB, user_id, com_id, like, dislike)
				errGet := apprec.GetAppreciationC(DB, com_id)
				response, errmarshal := json.Marshal(apprec)
				if err == nil || errGet == nil || errmarshal == nil {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusOK)
					w.Write(response)
					return
				}
			}
		}
		w.WriteHeader(500)
		w.Write([]byte(`{"error":"error lors de l'enregistrement"}`))
		return
	}
	w.WriteHeader(ErrorPage)
	w.Write([]byte(`{"error":"not alow"}`))
	return
}
