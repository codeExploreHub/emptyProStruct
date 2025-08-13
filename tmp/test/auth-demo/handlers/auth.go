package handlers

import (
	"GoLearn/emptyProStruct/tmp/test/auth-demo/models"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// 生产环境应该从安全配置读取
var jwtKey = []byte("zSV9r759mTjl+wl07SWvCgVbkMfeBKRazwL2rpLOv+8=") // openssl rand -base64 32

func Login(c *gin.Context) {
	var input struct {
		Username string `form:"username"`
		Password string `form:"password"`
	}

	if err := c.ShouldBind(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	fmt.Println("明文:", input.Password)
	fmt.Println("明文:", input.Username)
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		panic(err)
	}

	fmt.Println("哈希:", string(hashedPassword))
	// 实际项目中应从数据库查询
	user := models.User{
		ID:       1,
		Username: "admin",
		Password: "$2a$10$lbAyp1RZEHANEOkmbO/Vs.2fwLX699ehFgs3lzvM4d.oYF/WvXy7e", // 示例哈希
	}

	if !user.CheckPassword(input.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	// 创建Token
	expirationTime := time.Now().Add(24 * time.Hour)
	claims := &models.Claims{
		UserID: user.ID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(jwtKey)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token":   tokenString,
		"expires": expirationTime.Unix(),
	})
}

func Register(c *gin.Context) {
	// 注册逻辑类似，需要先Hash密码再存储
}

func Profile(c *gin.Context) {
	userID := c.GetUint("user_id")
	c.JSON(http.StatusOK, gin.H{"user_id": userID})
}

func Logout(c *gin.Context) {
	// JWT是无状态的，客户端只需删除Token即可
	c.JSON(http.StatusOK, gin.H{"message": "logged out"})
}
