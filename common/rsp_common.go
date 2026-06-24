package common

// JSONResult json 返回结构体
type JSONResult struct {
	Code uint32      `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data"`
}

// Response 响应数据结构
func Response(code uint32, message string, data interface{}) JSONResult {
	message = GetErrorMessage(code, message)
	return grantMap(code, message, data)
}

func grantMap(code uint32, message string, data interface{}) JSONResult {
	return JSONResult{
		Code: code,
		Msg:  message,
		Data: data,
	}
}
