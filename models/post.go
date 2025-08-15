package models

import "time"

type Post struct {
	PostId      string    `json:"id"`
	UserId      string    `json:"user_id"`
	PostContend string    `json:"post_content"`
	CreadoEn    time.Time `json:"creado_en"`
}
