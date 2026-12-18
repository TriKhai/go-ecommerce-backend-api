package routers

import (
	"github.com/TriKhai/go-ecommerce-backend-api/internal/controller"
	"github.com/gin-gonic/gin"
)

func NewRouter() *gin.Engine {
	r := gin.Default()

	v1 := r.Group("/v1/2026")
	{
		v1.GET("/ping/:name", controller.Pong)                        //v1/2026/ping/tri?uuid=123456 => free function
		v1.GET("/user/1", controller.NewUserController().GetUserById) //v1/2026/ping/tri?uuid=123456
		// v1.PUT("/ping", Pong)
		// v1.PATCH("/ping", Pong)
		// v1.DELETE("/ping", Pong)
	}

	// v2 := r.Group("/v2/2026")
	// {
	// 	v2.GET("/ping", Pong)
	// 	v2.PUT("/ping", Pong)
	// 	v2.PATCH("/ping", Pong)
	// 	v2.DELETE("/ping", Pong)
	// }

	return r
}
