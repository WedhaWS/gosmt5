package helper

import(
	"WedhaWS/go-fiber/model/domain"
	"WedhaWS/go-fiber/model/web"
)

func ToUserResponse(user domain.Users) web.UserResponse{
	return web.UserResponse{
		Id: user.Id,
		Username: user.Username,
	}
}