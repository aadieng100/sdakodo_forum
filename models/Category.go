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
