// Package result 把 HTTP 响应统一成 {code, msg, data}：
//
//	成功：{"code":0,"msg":"ok","data":{...}}，HTTP 200
//	失败：{"code":40100,"msg":"未登录或登录已失效"}，HTTP 状态码 = code / 100
package result

import (
	"context"
	"errors"
	"net/http"

	"github.com/hequan2017/go-micro-services-admin/common/errorx"

	"github.com/zeromicro/go-zero/core/logc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// Body 是统一的响应体。
type Body struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data,omitempty"`
}

// Init 注册全局的响应处理函数，API 服务启动时调用一次。
func Init() {
	httpx.SetOkHandler(func(_ context.Context, v any) any {
		return Body{Code: errorx.CodeOK, Msg: "ok", Data: v}
	})

	httpx.SetErrorHandlerCtx(func(ctx context.Context, err error) (int, any) {
		ce := errorx.From(err)
		if ce.HTTPStatus() >= http.StatusInternalServerError {
			// 5xx 不把细节返回给前端，原因记在这里
			logc.Errorf(ctx, "request failed: code=%d msg=%q cause=%+v", ce.Code, ce.Msg, errors.Unwrap(ce))
		}
		return ce.HTTPStatus(), Body{Code: ce.Code, Msg: ce.Msg}
	})
}
