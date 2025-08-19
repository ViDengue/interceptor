package interceptor

import (
	"connectrpc.com/connect"
)

const (
	UserInfoKey = "userInfo"
)

type Interceptor interface {
	Unary() connect.UnaryInterceptorFunc
}
