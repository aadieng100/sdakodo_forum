package models

import (
	"database/sql"
)

type Category struct {
	ID   int
	Name string
}

func (Cat *Category) GetCategory(db *sql.DB) ([]Category, error) {
	req := `SELECT * from Category;`
	row, err := db.Query(req)
	Cats := []Category{}
	if err != nil {
		return Cats, err
	}
	for row.Next() {
		row.Scan(&Cat.ID, &Cat.Name)
		Cats = append(Cats, *Cat)
	}
	return Cats, row.Err()
}
 
func (Cat *Category) Post_id(db *sql.DB,cat_id int) ([]int, error) {
	req:=`SELECT Pos_id FROM "Post_Category" WHERE "Cat_id"=?`
	row, err := db.Query(req,cat_id)
	Posts_id := []int{}
	if err != nil {
		return Posts_id, err
	}
	for row.Next() {
		var post_idd int
		row.Scan(&post_idd)
		Posts_id = append(Posts_id,post_idd)
	}
	return Posts_id,row.Err()
}