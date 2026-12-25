package systemlogic

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type DictTypeUpdateLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewDictTypeUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DictTypeUpdateLogic {
	return &DictTypeUpdateLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// DictTypeUpdate 修改字典类型的名称、状态、备注。编码不能改，接口的入参里也没有它。
func (l *DictTypeUpdateLogic) DictTypeUpdate(in *pb.DictTypeUpdateReq) (*pb.DictTypeUpdateResp, error) {
	typ, err := l.svcCtx.DictTypes.FindById(l.ctx, in.Id)
	if err != nil {
		return nil, err
	}
	name, err := validateName(in.Name, "字典名称")
	if err != nil {
		return nil, err
	}
	remark, err := validateOptionalText(in.Remark, "备注", maxRemarkLength)
	if err != nil {
		return nil, err
	}

	typ.Name = name
	typ.Status = normalizeStatus(in.Status)
	typ.Remark = remark
	if err := l.svcCtx.DictTypes.Update(l.ctx, typ); err != nil {
		return nil, err
	}
	return &pb.DictTypeUpdateResp{}, nil
}
