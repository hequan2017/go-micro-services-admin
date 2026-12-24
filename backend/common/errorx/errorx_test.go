package errorx

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestHTTPStatus(t *testing.T) {
	tests := []struct {
		code int
		want int
	}{
		{CodeInvalidParam, http.StatusBadRequest},
		{CodeLoginFailed, http.StatusBadRequest},
		{CodeUnauthorized, http.StatusUnauthorized},
		{CodeForbidden, http.StatusForbidden},
		{CodeNotFound, http.StatusNotFound},
		{CodeServerError, http.StatusInternalServerError},
		{CodeServiceUnavailable, http.StatusServiceUnavailable},
		{7, http.StatusInternalServerError}, // 不合法的错误码按 500 处理
	}
	for _, tt := range tests {
		if got := New(tt.code, "x").HTTPStatus(); got != tt.want {
			t.Errorf("code %d: HTTPStatus() = %d, want %d", tt.code, got, tt.want)
		}
	}
}

func TestGrpcRoundTrip(t *testing.T) {
	origin := Newf(CodeNotFound, "用户 %d 不存在", 42)
	restored := FromGrpcError(ToGrpcError(origin))

	ce, ok := restored.(*CodeError)
	if !ok {
		t.Fatalf("FromGrpcError() 返回的类型是 %T，想要 *CodeError", restored)
	}
	if ce.Code != CodeNotFound || ce.Msg != origin.Msg {
		t.Errorf("还原结果 = {%d, %q}，想要 {%d, %q}", ce.Code, ce.Msg, origin.Code, origin.Msg)
	}
	if !errors.Is(restored, ErrNotFound) {
		t.Error("errors.Is 应该能按业务码匹配到预定义错误 ErrNotFound")
	}
}

func TestToGrpcErrorHidesInternalDetails(t *testing.T) {
	err := ToGrpcError(errors.New("sql: password is hunter2"))

	st, ok := status.FromError(err)
	if !ok {
		t.Fatal("ToGrpcError 应该返回 gRPC status 错误")
	}
	if st.Code() != codes.Internal {
		t.Errorf("gRPC code = %v, 想要 Internal", st.Code())
	}
	if st.Message() != "服务器内部错误" {
		t.Errorf("gRPC message = %q，不应该包含内部细节", st.Message())
	}
}

func TestFromGrpcErrorWithoutCode(t *testing.T) {
	tests := []struct {
		grpcCode codes.Code
		wantCode int
	}{
		{codes.InvalidArgument, CodeInvalidParam},
		{codes.Unauthenticated, CodeUnauthorized},
		{codes.PermissionDenied, CodeForbidden},
		{codes.NotFound, CodeNotFound},
		{codes.Unavailable, CodeServiceUnavailable},
		{codes.DeadlineExceeded, CodeGatewayTimeout},
		{codes.Canceled, CodeClientClosed},
		{codes.ResourceExhausted, CodeTooManyCalls},
		{codes.Internal, CodeServerError},
	}
	for _, tt := range tests {
		ce := FromGrpcError(status.Error(tt.grpcCode, "x"))
		if ce.(*CodeError).Code != tt.wantCode {
			t.Errorf("gRPC %v: code = %d, want %d", tt.grpcCode, ce.(*CodeError).Code, tt.wantCode)
		}
	}
}

func TestContextErrors(t *testing.T) {
	// 连接还没建立就超时或者被取消时，grpc 返回的是裸的 context 错误，不是 status。
	// 三个入口都要把它归到对应的业务码，不能当成 500。
	tests := []struct {
		err      error
		wantCode int
	}{
		{context.DeadlineExceeded, CodeGatewayTimeout},
		{context.Canceled, CodeClientClosed},
		{fmt.Errorf("get perms: %w", context.Canceled), CodeClientClosed},
	}
	for _, tt := range tests {
		wrapped, _ := Wrap(tt.err).(*CodeError)
		fromGrpc, _ := FromGrpcError(tt.err).(*CodeError)
		results := map[string]*CodeError{"From": From(tt.err), "Wrap": wrapped, "FromGrpcError": fromGrpc}
		for name, ce := range results {
			if ce == nil || ce.Code != tt.wantCode {
				t.Errorf("%s(%v) = %v, want code %d", name, tt.err, ce, tt.wantCode)
			}
		}
	}
}

func TestClientClosedIsNotServerError(t *testing.T) {
	canceled := From(context.Canceled)
	// 被调用方取消的请求不算服务端出错：HTTP 层不会把它记成 5xx
	if canceled.HTTPStatus() != 499 {
		t.Errorf("HTTPStatus() = %d, want 499", canceled.HTTPStatus())
	}
	// 经过 gRPC 往返之后还是同一个业务码
	if ce := FromGrpcError(ToGrpcError(canceled)); !errors.Is(ce, canceled) {
		t.Errorf("gRPC round trip: code = %d, want %d", ce.(*CodeError).Code, canceled.Code)
	}
	// 已经是 CodeError 的错误不会被重新归类，哪怕它的原因里带着 context 错误
	business := New(CodeInvalidParam, "参数错误").WithCause(context.Canceled)
	if got := Wrap(business); !errors.Is(got, business) {
		t.Error("Wrap should keep an existing CodeError as is")
	}
}

func TestWrap(t *testing.T) {
	if Wrap(nil) != nil {
		t.Error("Wrap(nil) 应该返回 nil")
	}
	if got := Wrap(ErrForbidden); !errors.Is(got, ErrForbidden) {
		t.Error("Wrap 已经是 CodeError 的错误应该原样返回")
	}

	cause := errors.New("dial tcp: refused")
	wrapped := Wrap(cause)
	var ce *CodeError
	if !errors.As(wrapped, &ce) || ce.Code != CodeServerError {
		t.Errorf("Wrap(普通错误) = %v，想要业务码 %d 的 CodeError", wrapped, CodeServerError)
	}
	if !errors.Is(wrapped, cause) {
		t.Error("Wrap 应该保留原始错误，能被 errors.Is 找到")
	}
}
