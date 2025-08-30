package web

type UserUpdateRequest struct{
	Id int64 `json:"-" validate:"required"`
	Name string `json:"username" validate:"required,max=200,min=1"`
}