package systemlogic

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/common/errorx"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/model"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type DictTypeCreateLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewDictTypeCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DictTypeCreateLogic {
	return &DictTypeCreateLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// DictTypeCreate 新增字典类型，返回新字典的 ID。编码创建之后不能再改，页面靠它取字典数据。
func (l *DictTypeCreateLogic) DictTypeCreate(in *pb.DictTypeCreateReq) (*pb.DictTypeCreateResp, error) {
	if err := validateDictCode(in.Code); err != nil {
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

	exists, err := l.svcCtx.DictTypes.ExistsByCode(l.ctx, in.Code, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errorx.New(errorx.CodeAlreadyExists, "字典编码已存在")
	}

	typ := &model.DictType{
		Code:   in.Code,
		Name:   name,
		Status: normalizeStatus(in.Status),
		Remark: remark,
	}
	if err := l.svcCtx.DictTypes.Insert(l.ctx, typ); err != nil {
		return nil, err
	}
	return &pb.DictTypeCreateResp{Id: typ.ID}, nil
}
