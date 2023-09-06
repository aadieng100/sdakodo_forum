package models

import (
	"database/sql"
	"time"
)

type Posts struct {
	ID          int
	User_id     int
	Category_id int
	Title       string
	Content     string
	Image       string
	Date        time.Time
}

// ,
func GetPosts(db *sql.DB, pagination Pagination) ([]Post, error) {

	// Retrieve all post and the total number of records
	var posts []Post
	query := `SELECT ID, Use_id, Cat_id, Title, Content, Image, Date 
				FROM Post
				LIMIT $1 OFFSET $2
				`
	rows, err := db.Query(query, pagination.Limit(), pagination.Offset())
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var post Post
		err = rows.Scan(
			&post.ID,
			&post.User_id,
			&post.Category_id,
			&post.Title,
			&post.Content,
			&post.Image,
			&post.Date,
		)
		if err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return posts, nil
}

type TestData struct {
	Fname, Lname, Uname, Title, Content string
	Date                                time.Time
	Like, Dislike                       bool
}

