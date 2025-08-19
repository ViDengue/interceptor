package interceptor

import (
	"context"
	"log/slog"
	"strings"

	"connectrpc.com/connect"
	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

var _ Interceptor = (*AuthInterceptor[oidc.UserInfo])(nil)

type AuthInterceptor[T any] struct {
	oidcProvider *oidc.Provider
}

func NewAuthInterceptor[T any](oidcProvider *oidc.Provider) AuthInterceptor[T] {
	return AuthInterceptor[T]{
		oidcProvider: oidcProvider,
	}
}

func (a *AuthInterceptor[T]) Unary() connect.UnaryInterceptorFunc {
	interceptor := func(next connect.UnaryFunc) connect.UnaryFunc {
		return connect.UnaryFunc(func(
			ctx context.Context,
			req connect.AnyRequest,
		) (connect.AnyResponse, error) {
			authorization := req.Header().Get("Authorization")

			if !strings.HasPrefix(authorization, "Bearer ") {
				// do nothing if user is not authorized
				return next(ctx, req)
			}

			token := strings.Split(authorization, "Bearer ")[1]

			userInfo, err := a.oidcProvider.UserInfo(ctx, oauth2.StaticTokenSource(&oauth2.Token{AccessToken: token}))
			if err != nil {
				// do nothing if userinfo could not be fetched
				slog.Debug("Cannot get userInfo from remote server", UserInfoKey, userInfo)
				return next(ctx, req)
			}
			var parsed T
			err = userInfo.Claims(parsed)
			if err != nil {
				slog.Warn("Cannot parse userInfo", UserInfoKey, userInfo)
				return next(ctx, req)
			}

			// store userinfo to context
			ctx = context.WithValue(ctx, UserInfoKey, parsed)

			return next(ctx, req)
		})
	}
	return connect.UnaryInterceptorFunc(interceptor)
}

// Context returns a UserInfo implementation from the context if exists, and an "ok" key if type could be casted
func (a *AuthInterceptor[T]) Context(ctx context.Context) (*T, bool) {
	userInfo, ok := ctx.Value(UserInfoKey).(*T)
	if !ok {
		return nil, ok
	}

	return userInfo, true
}
