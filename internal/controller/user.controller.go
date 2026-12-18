package controller

import (
	"github.com/TriKhai/go-ecommerce-backend-api/internal/service"
	"github.com/TriKhai/go-ecommerce-backend-api/pkg/response"
	"github.com/gin-gonic/gin"
)

type UserController struct {
	userService *service.UserService
}

func NewUserController() *UserController {
	return &UserController{
		userService: service.NewUserService(),
	}
}

// uc user controller
// us user service
func (uc *UserController) GetUserById(c *gin.Context) {
	// response.SuccessResponse(c, response.ErrorCodeSuccess, []string{"User 1", "User 2"})
	response.ErrorResponse(c, response.ErrorCodeParamInvalid, "")
}
