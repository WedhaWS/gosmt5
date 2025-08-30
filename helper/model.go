package helper

import(
	"ArthaFreestyle/go-fiber/model/domain"
	"ArthaFreestyle/go-fiber/model/web"
)

func ToUserResponse(user domain.Users) web.UserResponse{
	return web.UserResponse{
		Id: user.Id,
		Username: user.Username,
	}
}