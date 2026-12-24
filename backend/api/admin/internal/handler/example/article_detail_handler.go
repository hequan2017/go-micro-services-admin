// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package example

import (
	"net/http"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/logic/example"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	"github.com/hequan2017/go-micro-services-admin/common/errorx"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 文章详情
func ArticleDetailHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ArticleIdReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, errorx.Newf(errorx.CodeInvalidParam, "参数错误: %v", err))
			return
		}

		l := example.NewArticleDetailLogic(r.Context(), svcCtx)
		resp, err := l.ArticleDetail(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
