// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package dashboard

import (
	"net/http"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/logic/dashboard"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 首页统计
func SummaryHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := dashboard.NewSummaryLogic(r.Context(), svcCtx)
		resp, err := l.Summary()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
