package model

type FormSubmit struct {
	Id          int64  `json:"id" field:"id"`
	Email       string `json:"email" field:"email"`
	UA          string `json:"ua" field:"ua"`
	IP          string `json:"ip" field:"ip"`
	CreatedTime int64  `json:"create_time" field:"create_time"`
}
