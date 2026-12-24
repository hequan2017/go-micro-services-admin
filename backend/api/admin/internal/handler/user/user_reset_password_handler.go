// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package user

import (
	"net/http"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/logic/user"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	"github.com/hequan2017/go-micro-services-admin/common/errorx"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 重置密码
func UserResetPasswordHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.UserResetPasswordReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, errorx.Newf(errorx.CodeInvalidParam, "参数错误: %v", err))
			return
		}

		l := user.NewUserResetPasswordLogic(r.Context(), svcCtx)
		err := l.UserResetPassword(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, nil)
		}
	}
}
