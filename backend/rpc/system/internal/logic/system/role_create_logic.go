package systemlogic

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/common/errorx"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/model"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type RoleCreateLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRoleCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RoleCreateLogic {
	return &RoleCreateLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// RoleCreate 新增角色并绑定菜单，返回新角色的 ID。
func (l *RoleCreateLogic) RoleCreate(in *pb.RoleCreateReq) (*pb.RoleCreateResp, error) {
	name, err := validateName(in.Name, "角色名称")
	if err != nil {
		return nil, err
	}
	if err := validateRoleCode(in.Code); err != nil {
		return nil, err
	}
	remark, err := validateOptionalText(in.Remark, "备注", maxRemarkLength)
	if err != nil {
		return nil, err
	}
	menus, err := loadMenus(l.ctx, l.svcCtx, in.MenuIds)
	if err != nil {
		return nil, err
	}

	exists, err := l.svcCtx.Roles.ExistsByCode(l.ctx, in.Code, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errorx.New(errorx.CodeAlreadyExists, "角色编码已存在")
	}

	role := &model.Role{
		Name:   name,
		Code:   in.Code,
		Status: normalizeStatus(in.Status),
		Sort:   in.Sort,
		Remark: remark,
	}
	if err := l.svcCtx.Roles.Insert(l.ctx, role, menus); err != nil {
		return nil, err
	}
	return &pb.RoleCreateResp{Id: role.ID}, nil
}
