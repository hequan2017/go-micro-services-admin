// Package interceptor 提供 API 与 RPC 之间的 gRPC 拦截器：
//   - 把当前登录用户的身份放进 metadata，RPC 服务可以直接从 ctx 取到；
//   - RPC 侧把业务错误编码进 gRPC status，API 侧再还原成 errorx.CodeError。
package interceptor

import (
	"context"
	"strconv"

	"github.com/hequan2017/go-micro-services-admin/common/ctxdata"
	"github.com/hequan2017/go-micro-services-admin/common/errorx"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

// gRPC metadata 里传递用户身份用的键
const (
	MetadataUserID   = "x-user-id"
	MetadataUsername = "x-username"
)

// UnaryClient 用在 API 服务：透传用户身份，并把 gRPC 错误还原成 CodeError。
func UnaryClient() grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		if userID := ctxdata.UserID(ctx); userID > 0 {
			ctx = metadata.AppendToOutgoingContext(ctx,
				MetadataUserID, strconv.FormatUint(userID, 10),
				MetadataUsername, ctxdata.Username(ctx))
		}
		return errorx.FromGrpcError(invoker(ctx, method, req, reply, cc, opts...))
	}
}

// UnaryServer 用在 RPC 服务：还原调用者身份，并把业务错误编码进 gRPC status。
func UnaryServer() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler) (any, error) {
		if md, ok := metadata.FromIncomingContext(ctx); ok {
			ctx = ctxdata.WithUser(ctx,
				ctxdata.ParseUserID(first(md.Get(MetadataUserID))),
				first(md.Get(MetadataUsername)))
		}

		resp, err := handler(ctx, req)
		return resp, errorx.ToGrpcError(err)
	}
}

func first(values []string) string {
	if len(values) > 0 {
		return values[0]
	}
	return ""
}
