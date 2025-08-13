package http

import (
	orderhttp "emptyProStruct/internal/http/order"

	"github.com/gin-gonic/gin"
)

func InitRouter(
	orderRouter *orderhttp.HTTPRouter,
) *gin.Engine {
	r := gin.Default()
	orderRouter.RegisterRoutes(r)
	return r
}
