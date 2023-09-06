package helper

import (
	"database/sql"
	"net/http"
	"time"
)

func SessionAddOrUpdate(db *sql.DB, sssid, useremail string) error {
	req := `SELECT sessionId,email,datefin from Session Where email='` + useremail + `';`
	// req:=fmt.Sprintf(`SELECT * from Session Where email=?;`)
	row, err := db.Query(req)
	var sessionid, email string
	var datef time.Time
	var errsession error
	if err != nil {

		return err
	}

	for row.Next() {
		row.Scan(&sessionid, &email, &datef)
	}

	if email == useremail {
		_, errsession = db.Exec("UPDATE Session SET sessionId=?, datefin=?;", sssid, time.Now().Add(time.Hour*24*3))
	} else {
		_, errsession = db.Exec("INSERT INTO Session (sessionId,email,datefin) VALUES(?,?,?);", sssid, useremail, time.Now().Add(time.Hour*24*3))
	}
	return errsession

}

func Auth(Db *sql.DB, r *http.Request) bool {

	sessionpi, err := r.Cookie("sessionid")
	if err != nil || sessionpi.String() == "" {
		return false
	}
	var Id int
	var sessionId, email string
	var datef time.Time
	req := `SELECT *from Session Where sessionId=?;`
	row, err := Db.Query(req, sessionpi.Value)

	if err != nil {
		return false
	}
	for row.Next() {
		row.Scan(&Id, &sessionId, &email, &datef)
	}

	if sessionId != "" && email != "" && datef.After(time.Now()) {
		return true
	}
	return false
}
