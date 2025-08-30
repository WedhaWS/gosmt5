package web

type UserResponse struct{
	Id int64 `json:"id"`
	Username string `json:"username"`
}