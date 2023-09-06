package models

import (
	"database/sql"
	"fmt"
	"math"
)

var ActualPage int

type Pagination struct {
	Page, PageSize int
}

type Metadata struct {
	CurrentPage, PageSize, FirstPage, LastPage, TotalRecords int
	Posts []Post
}

func (m Metadata) Iterate(n int) []int {
	var pages []int
	for i := 1; i <= n; i++ {
		pages = append(pages, i)
	}
	return pages
}

func (p Pagination) Limit() int {
	return p.PageSize
}

func (p Pagination) Offset() int {
	return (p.Page - 1) * p.PageSize
}

func GetTotalRecords(db *sql.DB) int {
	query := `SELECT COUNT(*) FROM Post
				`
	var count int
	err := db.QueryRow(query).Scan(&count)
	if err != nil {
		fmt.Println(err)
		return 0
	}
	return count
}

func GetMetadata(totalRecords, page, pageSize int) Metadata {
	if totalRecords == 0 {
		return Metadata{}
	}

	return Metadata{
		CurrentPage: page,
		PageSize:    pageSize,
		FirstPage:   1,
		LastPage:    int(math.Ceil(float64(totalRecords) / float64(pageSize))),
	}
}
