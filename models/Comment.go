package models

import (
	"database/sql"
	"fmt"
	"html"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Comment struct {
	ID      string
	User_id int
	Post_id int
	Like    bool
	Dislike bool
	Date    time.Time
	content string
}

func (Comments *Comment) RegisterComment(db *sql.DB, w http.ResponseWriter, r *http.Request) {
	session_Id, _ := r.Cookie("sessionid")
	var email string
	Reqmail := fmt.Sprintf("SELECT email FROM Session WHERE sessionId='%s'", session_Id.Value)
	row, err := db.Query(Reqmail)
	if err != nil {
		fmt.Println("error1")
		return
	}

	for row.Next() {
		row.Scan(&email)
	}
	var user User
	er := user.GetOneUser(db, email)
	if er != nil {
		fmt.Println("error2")
		return
	}
	url := r.URL.String()
	Id_Post, err0 := strconv.Atoi(strings.Split(url, "/")[len(strings.Split(url, "/"))-1])
	if err0 != nil {
		fmt.Println("error3")
		return
	}
	if strings.ToLower(r.Method) == "post" {
		Comments.Post_id = Id_Post
		Comments.User_id = user.Id
		Comments.content = html.EscapeString(r.FormValue("content"))
		fmt.Println(r.FormValue("content"), "Err")
		err := Comments.InsertComment(db, Comments.content, Comments.Post_id, Comments.User_id)
		if err != nil {

			fmt.Println("error4")
			return
		}
	}

}
func (Comments *Comment) InsertComment(db *sql.DB, content string, Pos_id, Use_id int) error {
	req := `INSERT INTO Comment ( Pos_id,Use_id,content,date) VALUES (?,?,?)`
	_, err := db.Exec(req, Pos_id, Use_id, content, time.Now())
	return err

}
