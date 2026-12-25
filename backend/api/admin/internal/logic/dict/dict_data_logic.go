package dict

import (
	"context"
	"strings"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/convert"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	system "github.com/hequan2017/go-micro-services-admin/rpc/system/client/system"

	"github.com/zeromicro/go-zero/core/logx"
)

type DictDataLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 按编码取字典数据
func NewDictDataLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DictDataLogic {
	return &DictDataLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// DictData 按编码批量取字典数据，页面渲染时用。任何登录用户都能取，不校验权限码。
func (l *DictDataLogic) DictData(req *types.DictDataReq) (resp *types.DictDataResp, err error) {
	codes := make([]string, 0, 8)
	for _, code := range strings.Split(req.Codes, ",") {
		if code = strings.TrimSpace(code); code != "" {
			codes = append(codes, code)
		}
	}

	result, err := l.svcCtx.System.DictData(l.ctx, &system.DictDataReq{Codes: codes})
	if err != nil {
		return nil, err
	}
	return &types.DictDataResp{Data: convert.DictData(result.Data)}, nil
}
