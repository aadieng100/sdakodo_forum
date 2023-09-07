package models

import (
	"database/sql"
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

func (post *Post) GetAllPost(db *sql.DB, pagination Pagination) (error, []AllPost) {

	Allpost := []AllPost{}

	req := `SELECT p.id,p.title,p.content,p."date",u.username, 
	( SELECT count(*) FROM "Appreciation" "a" WHERE p.id=a."Pos_id" & "like"=true) as "likes",
	( SELECT count(*) FROM "Appreciation" "a" WHERE p.id=a."Pos_id" & "dislike"=1) as "dislikes",
	( SELECT count(*) FROM "Comment" "c" WHERE p.id=c."Pos_id" ) as "Comments" 
	 FROM "Post"  "p" inner JOIN "User" "u" ON p."Use_id"=u.id LIMIT $1 OFFSET $2;`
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
func (post *Post) InsertPost(db *sql.DB, title,content string, user_id,cat_id int) error{
	req:=`INSERT INTO Post (Cat_id,Use_id,title,content,date) VALUES (?,?,?,?,?)`
	_,err:=db.Exec(req,cat_id,user_id,title,content,time.Now())
	return err

}