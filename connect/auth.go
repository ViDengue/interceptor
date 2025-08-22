package interceptor

import (
	"context"
	"errors"
	"strings"

	"connectrpc.com/connect"
	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

var _ Interceptor = (*AuthInterceptor[oidc.UserInfo])(nil)

var (
	ErrNoAuthHeader          = errors.New("authentication header not present")
	ErrCouldNotFetchUserInfo = errors.New("user info could not be fetch from remote endpoint")
	ErrParseError            = errors.New("could not parse user info")
)

type AuthInterceptor[T any] struct {
	oidcProvider *oidc.Provider
}

func NewAuthInterceptor[T any](oidcProvider *oidc.Provider) AuthInterceptor[T] {
	return AuthInterceptor[T]{
		oidcProvider: oidcProvider,
	}
}

func (a *AuthInterceptor[T]) Unary() connect.UnaryInterceptorFunc {
	return connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return connect.UnaryFunc(func(
			ctx context.Context,
			req connect.AnyRequest,
		) (connect.AnyResponse, error) {
			authorization := req.Header().Get("Authorization")

			userInfo, err := a.parseUserInfo(ctx, authorization)
			if err != nil {
				return next(ctx, req)
			}

			// store userinfo to context
			ctx = context.WithValue(ctx, UserInfoKey, userInfo)

			return next(ctx, req)
		})
	})
}

func (a *AuthInterceptor[T]) StreamingHandler(next connect.StreamingHandlerFunc) connect.StreamingHandlerFunc {
	return connect.StreamingHandlerFunc(func(
		ctx context.Context,
		conn connect.StreamingHandlerConn,
	) error {
		authorization := conn.RequestHeader().Get("Authorization")

		userInfo, err := a.parseUserInfo(ctx, authorization)
		if err != nil {
			// do nothing if user happens
			return next(ctx, conn)
		}

		// store userinfo to context
		ctx = context.WithValue(ctx, UserInfoKey, userInfo)

		return next(ctx, conn)
	})
}

// Context returns a UserInfo implementation from the context if exists, and an "ok" key if type could be casted
func (a *AuthInterceptor[T]) Context(ctx context.Context) (*T, bool) {
	userInfo, ok := ctx.Value(UserInfoKey).(*T)
	if !ok {
		return nil, ok
	}

	return userInfo, true
}

// parseUserInfo returns an UserInfo implementation from the authorization string, and an error
func (a *AuthInterceptor[T]) parseUserInfo(ctx context.Context, authorization string) (t T, _ error) {
	if !strings.HasPrefix(authorization, "Bearer ") {
		return t, ErrNoAuthHeader
	}

	token := strings.Split(authorization, "Bearer ")[1]

	userInfo, err := a.oidcProvider.UserInfo(ctx, oauth2.StaticTokenSource(&oauth2.Token{AccessToken: token}))
	if err != nil {
		return t, ErrCouldNotFetchUserInfo
	}

	var parsed T
	err = userInfo.Claims(parsed)
	if err != nil {
		return t, ErrParseError
	}

	return parsed, nil
}
