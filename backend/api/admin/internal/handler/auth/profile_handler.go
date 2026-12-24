// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package auth

import (
	"net/http"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/logic/auth"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 当前用户信息
func ProfileHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := auth.NewProfileLogic(r.Context(), svcCtx)
		resp, err := l.Profile()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
