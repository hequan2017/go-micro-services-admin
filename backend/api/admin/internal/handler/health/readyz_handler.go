// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package health

import (
	"net/http"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/logic/health"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 就绪探针：Redis 和各个 RPC 服务都连得上才返回 200，否则 503
func ReadyzHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := health.NewReadyzLogic(r.Context(), svcCtx)
		resp, err := l.Readyz()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
