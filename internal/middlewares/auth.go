package middlewares

import (
	"crypto/md5"
	"emptyProStruct/internal/library/config"
	"emptyProStruct/internal/library/response"
	"encoding/hex"
	"fmt"
	"net/url"
	"sort"
	"unsafe"

	"github.com/gin-gonic/gin"
)

func Auth(ctx *gin.Context) {
	token := ctx.GetHeader("token")
	if token == "" {
		response.Abort(ctx, response.ArgError, "token不能为空")
		return
	}
	// 校验token
	ak, exit := ctx.GetPostForm("ak")
	if !exit {
		ak = "testak"
	}
	sk, ok := config.Conf.Auths[ak]
	if !ok {
		response.Abort(ctx, response.ArgError, "ak不存在")
		return
	}
	expectedToken := createToken(ctx.Request.Form, sk.SK)
	fmt.Println("expectedToken:", expectedToken)
	fmt.Println("token:", token)
	if token != expectedToken {
		response.Abort(ctx, response.ArgError, "token错误")
		return
	}
	ctx.Next()
}

func createToken(q url.Values, sk string) string {
	params := make(map[string]string, len(q))
	for k := range q {
		if k == "token" {
			continue
		}
		params[k] = q.Get(k)
	}
	// 生成token,先按字典排序，在md5加密
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	buf := make([]byte, 0, 64)
	sort.Strings(keys)
	// 拼接参数
	for _, k := range keys {
		v, ok := params[k]
		if !ok {
			continue
		}
		buf = append(buf, k...)
		buf = append(buf, "="...)
		buf = append(buf, v...)
		buf = append(buf, "&"...)
	}
	// 拼接密钥
	skStr := "sk=" + sk
	buf = append(buf, skStr...)
	// 转为字符串
	str := *(*string)(unsafe.Pointer(&buf))
	fmt.Println(str)
	hasher := md5.New()
	hasher.Write([]byte(str))
	hashString := hex.EncodeToString(hasher.Sum(nil))
	return hashString
}
