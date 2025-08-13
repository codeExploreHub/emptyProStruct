package main

import (
	"GoLearn/emptyProStruct/tmp/test/auth-demo/handlers"
	"GoLearn/emptyProStruct/tmp/test/auth-demo/middleware"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// 公共路由
	public := r.Group("/api")
	{
		public.POST("/login", handlers.Login)
		public.POST("/register", handlers.Register)
	}

	// 需要认证的路由
	protected := r.Group("/api")
	protected.Use(middleware.JWTAuth())
	{
		protected.GET("/profile", handlers.Profile)
		protected.POST("/logout", handlers.Logout)
	}

	log.Fatal(r.Run(":8080"))
}
