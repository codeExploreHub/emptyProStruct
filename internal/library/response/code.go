package response

const (
	// OK 响应成功
	OK = 0

	// ERROR 响应失败,通用错误
	ArgError = 1000 // 参数错误

	//
	DBWError = 2000 // 数据库写错误
	DBRError = 2001 // 数据库读错误
	DBUError = 2002 // 数据库更新错误
)

var msg = map[int]string{
	OK:       "success",
	ArgError: "参数错误",
	DBWError: "数据库写错误",
	DBRError: "数据库读错误",
	DBUError: "数据库更新错误",
}
