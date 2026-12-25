package systemlogic

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/common/errorx"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type DictTypeDeleteLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewDictTypeDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DictTypeDeleteLogic {
	return &DictTypeDeleteLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// DictTypeDelete 删除没有字典项的字典类型。有字典项时要先删干净，免得一下删掉一大片。
func (l *DictTypeDeleteLogic) DictTypeDelete(in *pb.DictTypeDeleteReq) (*pb.DictTypeDeleteResp, error) {
	typ, err := l.svcCtx.DictTypes.FindById(l.ctx, in.Id)
	if err != nil {
		return nil, err
	}

	counts, err := l.svcCtx.DictTypes.CountItems(l.ctx, []string{typ.Code})
	if err != nil {
		return nil, err
	}
	if count := counts[typ.Code]; count > 0 {
		return nil, errorx.Newf(errorx.CodeHasRelations, "这个字典下还有 %d 个字典项，请先删除它们", count)
	}

	if err := l.svcCtx.DictTypes.Delete(l.ctx, typ.ID); err != nil {
		return nil, err
	}
	return &pb.DictTypeDeleteResp{}, nil
}
