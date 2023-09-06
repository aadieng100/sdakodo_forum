package models

import "time"

type Appreciation struct {
	ID      int
	Like    bool
	Dislike bool
	Date    time.Time
}

