// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package menu

import (
	"net/http"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/logic/menu"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 菜单树（管理用，包含全部菜单）
func MenuListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := menu.NewMenuListLogic(r.Context(), svcCtx)
		resp, err := l.MenuList()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
