package models

import (
	"database/sql"
	"time"
)

type Appreciation struct {
	ID      int
	Like    int
	Dislike int
	Pos_id  int
	Com_id  int
	Use_id  int
	Date    time.Time
}
type ALlApprec struct {
	Likes, Dislike int
}

func (apprec *ALlApprec) AddAppreciation(db *sql.DB, user_id, post_id, like, dislike int) error {
	req := `SELECT id,Use_id,like, dislike FROM Appreciation WHERE Pos_id=? AND  Use_id=?;`

	row, err := db.Query(req, post_id, user_id)
	if err != nil {
		return err
	}
	appr := Appreciation{}
	for row.Next() {
		row.Scan(&appr.ID, &appr.Use_id, &appr.Like, &appr.Dislike)
	}
	if appr.Use_id == user_id {

		if like > 0 {
			if like+appr.Like > 1 {
				return apprec.Update(db, user_id, post_id, 0, "like")
			} else {
				apprec.Update(db, user_id, post_id, 1, "like")
				return apprec.Update(db, user_id, post_id, 0, "dislike")
			}
		} else if dislike > 0 {
			if dislike+appr.Dislike > 1 {
				return apprec.Update(db, user_id, post_id, 0, "dislike")
			} else {
				apprec.Update(db, user_id, post_id, 0, "like")
				return apprec.Update(db, user_id, post_id, 1, "dislike")
			}
		}
	} else {
		req := `INSERT INTO Appreciation (Use_id,Pos_id,like, dislike) VALUES(?,?,?,?);`
		_, erreq := db.Exec(req, user_id, post_id, like, dislike)
		return erreq
	}

	return row.Err()
}

func (apprec *ALlApprec) Update(db *sql.DB, user_id, post_id int, value int, colone string) error {
	req := `UPDATE Appreciation SET ` + colone + `=? WHERE Use_id=? AND  Pos_id=?;`
	_, err := db.Exec(req, value, user_id, post_id)
	return err
}

func (Apprec *ALlApprec) GetAppreciation(db *sql.DB, post_id int) error {
	req := `SELECT count(*) as like  , (SELECT count(*) FROM Appreciation WHERE pos_id=? AND dislike=1) as dislike FROM Appreciation WHERE pos_id=? AND like=1;`
	row, err := db.Query(req, post_id, post_id)
	if err != nil {
		return err
	}
	for row.Next() {
		row.Scan(&Apprec.Likes, &Apprec.Dislike)
	}

	return row.Err()
}

// APPRECIATION COMMENT

func (apprec *ALlApprec) AddAppreciationC(db *sql.DB, user_id, com_id, like, dislike int) error {
	req := `SELECT id,Use_id,like, dislike FROM Appreciation WHERE Com_id=? AND  Use_id=?;`

	row, err := db.Query(req, com_id, user_id)
	if err != nil {
		return err
	}
	appr := Appreciation{}
	for row.Next() {
		row.Scan(&appr.ID, &appr.Use_id, &appr.Like, &appr.Dislike)
	}
	if appr.Use_id == user_id {

		if like > 0 {
			if like+appr.Like > 1 {
				return apprec.UpdateC(db, user_id, com_id, 0, "like")
			} else {
				apprec.UpdateC(db, user_id, com_id, 1, "like")
				return apprec.UpdateC(db, user_id, com_id, 0, "dislike")
			}
		} else if dislike > 0 {
			if dislike+appr.Dislike > 1 {
				return apprec.UpdateC(db, user_id, com_id, 0, "dislike")
			} else {
				apprec.UpdateC(db, user_id, com_id, 0, "like")
				return apprec.UpdateC(db, user_id, com_id, 1, "dislike")
			}
		}
	} else {
		req := `INSERT INTO Appreciation (Use_id,Com_id,like, dislike,Pos_id) VALUES(?,?,?,?,0);`
		_, erreq := db.Exec(req, user_id, com_id, like, dislike)
		return erreq
	}

	return row.Err()
}

func (apprec *ALlApprec) UpdateC(db *sql.DB, user_id, com_id int, value int, colone string) error {
	req := `UPDATE Appreciation SET ` + colone + `=? WHERE Use_id=? AND  Com_id=?;`
	_, err := db.Exec(req, value, user_id, com_id)
	return err
}

func (Apprec *ALlApprec) GetAppreciationC(db *sql.DB, com_id int) error {
	req := `SELECT count(*) as like  , (SELECT count(*) FROM Appreciation WHERE Com_id=? AND dislike=1) as dislike FROM Appreciation WHERE Com_id=? AND like=1;`
	row, err := db.Query(req, com_id, com_id)
	if err != nil {
		return err
	}
	for row.Next() {
		row.Scan(&Apprec.Likes, &Apprec.Dislike)
	}

	return row.Err()
}
