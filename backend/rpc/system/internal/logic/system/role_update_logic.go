package systemlogic

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/common/auth"
	"github.com/hequan2017/go-micro-services-admin/common/errorx"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/model"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type RoleUpdateLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRoleUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RoleUpdateLogic {
	return &RoleUpdateLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// RoleUpdate 修改角色的名称、编码、状态、排序、备注。菜单绑定走 RoleSetMenus。
func (l *RoleUpdateLogic) RoleUpdate(in *pb.RoleUpdateReq) (*pb.RoleUpdateResp, error) {
	name, err := validateName(in.Name, "角色名称")
	if err != nil {
		return nil, err
	}

	role, err := l.svcCtx.Roles.FindById(l.ctx, in.Id)
	if err != nil {
		return nil, err
	}
	// 内置的超级管理员角色只有超级管理员能改
	if err := requireSuperAdmin(l.ctx, l.svcCtx, role.Code == auth.SuperAdminRole); err != nil {
		return nil, err
	}
	remark, err := validateOptionalText(in.Remark, "备注", maxRemarkLength)
	if err != nil {
		return nil, err
	}

	if role.Code == auth.SuperAdminRole {
		// 内置的超级管理员角色不能改编码，也不能停用
		if in.Code != auth.SuperAdminRole {
			return nil, errorx.New(errorx.CodeInvalidParam, "内置角色编码不能修改")
		}
		if normalizeStatus(in.Status) == model.StatusDisabled {
			return nil, errorx.New(errorx.CodeInvalidParam, "内置的超级管理员角色不能停用")
		}
	} else if err := validateRoleCode(in.Code); err != nil {
		return nil, err
	}

	exists, err := l.svcCtx.Roles.ExistsByCode(l.ctx, in.Code, in.Id)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errorx.New(errorx.CodeAlreadyExists, "角色编码已存在")
	}

	role.Name = name
	role.Code = in.Code
	role.Status = normalizeStatus(in.Status)
	role.Sort = in.Sort
	role.Remark = remark
	if err := l.svcCtx.Roles.Update(l.ctx, role); err != nil {
		return nil, err
	}

	// 角色启停会影响所有拥有它的用户，全量失效最简单
	return &pb.RoleUpdateResp{}, auth.InvalidateAllPerms(l.ctx, l.svcCtx.Redis)
}
