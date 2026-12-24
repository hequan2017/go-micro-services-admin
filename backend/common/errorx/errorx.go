// Package errorx 定义全链路统一的错误码和错误类型。
//
// 错误码是 5 位数字：前 3 位是对应的 HTTP 状态码，后 2 位是序号，0 表示成功。
// 例如 40001 表示 HTTP 400 下的第 1 个业务错误。这样 API 层用 code/100 就能算出
// HTTP 状态码，前端只需判断 code 是否为 0。
//
// 错误跨 gRPC 传递时，业务码放在 status details 里，见 ToGrpcError / FromGrpcError。
package errorx

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	CodeOK = 0

	// 400：请求有误
	CodeInvalidParam  = 40000 // 参数校验失败
	CodeLoginFailed   = 40001 // 用户名或密码错误
	CodeUserDisabled  = 40002 // 账号已被禁用
	CodeAlreadyExists = 40003 // 记录已存在
	CodeHasRelations  = 40004 // 存在关联数据，不允许操作
	CodeTooManyCalls  = 42900 // 请求过于频繁

	// 401 / 403 / 404
	CodeUnauthorized = 40100 // 未登录或登录已失效
	CodeForbidden    = 40300 // 没有操作权限
	CodeNotFound     = 40400 // 记录不存在
	// 499 不是标准状态码，借自 nginx：请求在完成前被调用方取消（浏览器关闭、刷新页面）
	CodeClientClosed = 49900 // 调用方取消了请求

	// 5xx：服务端错误
	CodeServerError        = 50000 // 服务器内部错误
	CodeServiceUnavailable = 50300 // 依赖的服务不可用
	CodeGatewayTimeout     = 50400 // 依赖的服务响应超时
)

// gRPC status details 里标记业务码用的约定
const (
	grpcReason   = "GOMS_CODE_ERROR"
	grpcDomain   = "go-micro-services-admin"
	grpcMetaCode = "code"
)

// 常用的预定义错误。CodeError 不可变，可以直接共享。
var (
	ErrInvalidParam = New(CodeInvalidParam, "参数错误")
	ErrLoginFailed  = New(CodeLoginFailed, "用户名或密码错误")
	ErrUnauthorized = New(CodeUnauthorized, "未登录或登录已失效")
	ErrForbidden    = New(CodeForbidden, "没有操作权限")
	ErrNotFound     = New(CodeNotFound, "记录不存在")
)

// CodeError 是带业务码的错误。对外只暴露 Code 和 Msg，cause 只用于日志和 errors.Is / errors.As。
type CodeError struct {
	Code  int
	Msg   string
	cause error
}

// New 创建一个业务错误。
func New(code int, msg string) *CodeError {
	return &CodeError{Code: code, Msg: msg}
}

// Newf 创建一个带格式化消息的业务错误。
func Newf(code int, format string, a ...any) *CodeError {
	return New(code, fmt.Sprintf(format, a...))
}

// Wrap 把任意错误归一成 CodeError：已经是 CodeError 的原样返回；
// context 错误按"调用方取消"和"超时"归类；其余的（数据库、Redis 等基础设施错误）归为服务器内部错误并保留原因。
func Wrap(err error) error {
	if err == nil {
		return nil
	}
	var ce *CodeError
	if errors.As(err, &ce) {
		return err
	}
	return fromContextError(err)
}

// WithCause 记录内部原因，方便排查；不会出现在返回给前端的内容里。
func (e *CodeError) WithCause(cause error) *CodeError {
	return &CodeError{Code: e.Code, Msg: e.Msg, cause: cause}
}

func (e *CodeError) Error() string {
	return e.Msg
}

func (e *CodeError) Unwrap() error {
	return e.cause
}

// Is 让 errors.Is 按"业务码相同"来判断，跨 RPC 还原出来的错误也能匹配预定义错误。
func (e *CodeError) Is(target error) bool {
	t, ok := target.(*CodeError)
	return ok && t.Code == e.Code
}

// HTTPStatus 由错误码推出 HTTP 状态码。
func (e *CodeError) HTTPStatus() int {
	s := e.Code / 100
	if s < http.StatusBadRequest || s > 599 {
		return http.StatusInternalServerError
	}
	return s
}

// From 把任意错误归一成 *CodeError：gRPC 错误会还原业务码；
// context 错误按"调用方取消"和"超时"归类；其余的归为服务器内部错误并保留原因。
func From(err error) *CodeError {
	if err == nil {
		return nil
	}
	var ce *CodeError
	if errors.As(err, &ce) {
		return ce
	}
	if st, ok := status.FromError(err); ok {
		return fromGrpcStatus(st)
	}
	return fromContextError(err)
}

// fromContextError 把裸的 context 错误归成业务码，其余的归为服务器内部错误。
// 被调用方取消的请求不算服务端出错，所以单独给了一个 499。
func fromContextError(err error) *CodeError {
	switch {
	case errors.Is(err, context.Canceled):
		return New(CodeClientClosed, "请求已被调用方取消")
	case errors.Is(err, context.DeadlineExceeded):
		return New(CodeGatewayTimeout, "依赖的服务响应超时").WithCause(err)
	default:
		return New(CodeServerError, "服务器内部错误").WithCause(err)
	}
}

// ToGrpcError 把错误编码成 gRPC status，业务码放在 details 里，调用方用 FromGrpcError 还原。
// 框架层产生的 gRPC 错误（超时、熔断等）原样透传；非 CodeError 的一律按服务器内部错误处理，
// 避免把内部细节暴露给调用方。
func ToGrpcError(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := status.FromError(err); ok {
		return err
	}

	ce := From(err)
	st := status.New(httpToGrpcCode(ce.HTTPStatus()), ce.Msg)
	if detailed, derr := st.WithDetails(&errdetails.ErrorInfo{
		Reason:   grpcReason,
		Domain:   grpcDomain,
		Metadata: map[string]string{grpcMetaCode: strconv.Itoa(ce.Code)},
	}); derr == nil {
		st = detailed
	}
	return st.Err()
}

// FromGrpcError 还原 gRPC 错误里携带的业务码；没有业务码的按 gRPC 状态码归类。
func FromGrpcError(err error) error {
	if err == nil {
		return nil
	}
	st, ok := status.FromError(err)
	if !ok {
		// 连接还没建立就超时或者被取消时，grpc 返回的是原始的 context 错误，不是 status
		return fromContextError(err)
	}
	for _, d := range st.Details() {
		info, isInfo := d.(*errdetails.ErrorInfo)
		if !isInfo || info.GetReason() != grpcReason {
			continue
		}
		code, cerr := strconv.Atoi(info.GetMetadata()[grpcMetaCode])
		if cerr != nil {
			break
		}
		return New(code, st.Message())
	}
	return fromGrpcStatus(st)
}

func fromGrpcStatus(st *status.Status) *CodeError {
	switch st.Code() {
	case codes.Unauthenticated:
		return New(CodeUnauthorized, "未登录或登录已失效")
	case codes.PermissionDenied:
		return New(CodeForbidden, "没有操作权限")
	case codes.NotFound:
		return New(CodeNotFound, "记录不存在")
	case codes.InvalidArgument:
		return Newf(CodeInvalidParam, "参数错误: %s", st.Message())
	case codes.DeadlineExceeded:
		return New(CodeGatewayTimeout, "依赖的服务响应超时")
	case codes.Unavailable:
		return New(CodeServiceUnavailable, "依赖的服务暂不可用，请稍后重试")
	case codes.ResourceExhausted:
		return New(CodeTooManyCalls, "请求过于频繁，请稍后重试")
	case codes.Canceled:
		return New(CodeClientClosed, "请求已被调用方取消")
	default:
		return New(CodeServerError, "服务器内部错误").WithCause(errors.New(st.Message()))
	}
}

func httpToGrpcCode(httpStatus int) codes.Code {
	switch httpStatus {
	case http.StatusBadRequest:
		return codes.InvalidArgument
	case http.StatusUnauthorized:
		return codes.Unauthenticated
	case http.StatusForbidden:
		return codes.PermissionDenied
	case http.StatusNotFound:
		return codes.NotFound
	case http.StatusTooManyRequests:
		return codes.ResourceExhausted
	case http.StatusServiceUnavailable:
		return codes.Unavailable
	case http.StatusGatewayTimeout:
		return codes.DeadlineExceeded
	case CodeClientClosed / 100:
		return codes.Canceled
	default:
		return codes.Internal
	}
}
