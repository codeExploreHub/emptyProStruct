package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type JSONResponse struct {
	Status int         `json:"status"`
	Msg    string      `json:"msg,omitempty"`
	Data   interface{} `json:"data,omitempty"`
	LogID  string      `json:"logId,omitempty"`
}

func Success(ctx *gin.Context, data any) {
	resp := JSONResponse{
		Status: http.StatusOK,
		Data:   data,
		Msg:    "success",
		LogID:  ctx.GetString("logId"),
	}
	ctx.JSON(http.StatusOK, resp)
}

func Error(ctx *gin.Context, code int, msg string) {
	resp := JSONResponse{
		Status: code,
		Msg:    msg,
		LogID:  ctx.GetString("logId"),
	}
	ctx.JSON(code, resp)
}

func Abort(ctx *gin.Context, code int, msg string) {
	resp := JSONResponse{
		Status: code,
		Msg:    msg,
		LogID:  ctx.GetString("logId"),
	}
	ctx.AbortWithStatusJSON(http.StatusOK, resp)
}
