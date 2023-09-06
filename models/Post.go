package models

import (
	"database/sql"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type Post struct {
	ID          int
	User_id     int
	Category_id int
	Title       string
	Content     string
	Image       string
	Date        time.Time
}

type AllPost struct {
	OnePost     Post
	OneUser     User
	Nbrlike     int
	NbrDislike  int
	NbrComments int
}

var PostTable = "Post"

func (post *Post) GetAllPost(db *sql.DB, pagination Pagination) (error, []AllPost) {

	Allpost := []AllPost{}

	req := `SELECT p.id,p.title,p.content,p."date",u.username, 
	( SELECT count(*) FROM "Appreciation" "a" WHERE p.id=a."Pos_id" & "like"=true) as "likes",
	( SELECT count(*) FROM "Appreciation" "a" WHERE p.id=a."Pos_id" & "dislike"=1) as "dislikes",
	( SELECT count(*) FROM "Comment" "c" WHERE p.id=c."Pos_id" ) as "Comments" 
	 FROM "Post"  "p" inner JOIN "User" "u" ON p."Use_id"=u.id ;`
	row, err := db.Query(req, pagination.Limit(), pagination.Offset())
	if err != nil {
		return err, []AllPost{}
	}
	for row.Next() {
		user := User{}
		OnePosts := AllPost{OneUser: user, OnePost: *post}
		row.Scan(&OnePosts.OnePost.ID, &OnePosts.OnePost.Title, &OnePosts.OnePost.Content, &OnePosts.OnePost.Date, &OnePosts.OneUser.Username, &OnePosts.Nbrlike, &OnePosts.NbrDislike, &OnePosts.NbrComments)
		Allpost = append(Allpost, OnePosts)
	}

	return row.Err(), Allpost
}

func (Posts *Post) RegisterPost(db *sql.DB, w http.ResponseWriter, r *http.Request) {
	session_Id, _ := r.Cookie("sessionid")
	var email string
	Reqmail := fmt.Sprintf("SELECT email FROM Session WHERE sessionId='%s'", session_Id.Value)

	row, err := db.Query(Reqmail)

	if err != nil {
		fmt.Println(err, "error")
		return
	}
	for row.Next() {
		row.Scan(&email)
	}
	var user User
	er := user.GetOneUser(db, email)
	if er != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(email)
	Posts.User_id = user.Id
	Posts.Category_id = 3
	Posts.Title = r.FormValue("title")
	Posts.Content = r.FormValue("content")
	//Posts.Image = r.FormValue("image")
	Posts.Date = time.Now()
}
func (Posts *Post) InsertDataToPost(db *sql.DB, cat_id, user_id int, date time.Time, data ...string) error {
	req := fmt.Sprintf("INSERT INTO %s (Cat_id, Use_id, title, content, image, date) VALUES('%d', '%d', '%s','%v');", PostTable, cat_id, user_id, strings.Join(data, " ','"), date)
	dat, err := db.Prepare(req)
	if err != nil {
		return nil
	}
	_, errs := dat.Exec()

	return errs
}
