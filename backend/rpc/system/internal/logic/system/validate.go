package systemlogic

import (
	"context"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/hequan2017/go-micro-services-admin/common/auth"
	"github.com/hequan2017/go-micro-services-admin/common/errorx"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/model"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/svc"
)

var (
	usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_]{3,32}$`)
	roleCodePattern = regexp.MustCompile(`^[a-z][a-z0-9_]{1,31}$`)
	// 权限码形如 system:user:create
	permissionPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*(?::[a-z][a-z0-9_]*)+$`)
)

const (
	minPasswordLength = 6
	maxPasswordLength = 32
	// maxNameLength 是名称类字段的最大长度（字符数），与表结构 varchar(64) 对应
	maxNameLength = 64
	// maxMenuDepth 是菜单树允许的最大层级，沿着上级往上找祖先时用来防止数据成环
	maxMenuDepth = 32
)

func validateUsername(username string) error {
	if !usernamePattern.MatchString(username) {
		return errorx.Newf(errorx.CodeInvalidParam, "用户名只能是 3 到 32 位的字母、数字或下划线")
	}
	return nil
}

func validatePassword(password string) error {
	if length := len(password); length < minPasswordLength || length > maxPasswordLength {
		return errorx.Newf(errorx.CodeInvalidParam, "密码长度必须在 %d 到 %d 位之间", minPasswordLength, maxPasswordLength)
	}
	return nil
}

// validateName 去掉首尾空白并校验名称类字段，返回处理后的值。
func validateName(name, label string) (string, error) {
	name = strings.TrimSpace(name)
	if length := utf8.RuneCountInString(name); length == 0 || length > maxNameLength {
		return "", errorx.Newf(errorx.CodeInvalidParam, "%s不能为空，且不能超过 %d 个字符", label, maxNameLength)
	}
	return name, nil
}

func validateRoleCode(code string) error {
	if !roleCodePattern.MatchString(code) {
		return errorx.Newf(errorx.CodeInvalidParam, "角色编码只能是小写字母开头的 2 到 32 位小写字母、数字或下划线")
	}
	return nil
}

func validatePermission(code string) error {
	if !permissionPattern.MatchString(code) {
		return errorx.Newf(errorx.CodeInvalidParam, "权限码格式不对，应形如 system:user:create")
	}
	return nil
}

// normalizeStatus 把状态归一到 1（启用）或 0（禁用），其它值都当作禁用。
func normalizeStatus(status uint32) uint32 {
	if status == model.StatusEnabled {
		return model.StatusEnabled
	}
	return model.StatusDisabled
}

// protectLastSuperAdmin 保证系统里始终留着一个启用的超级管理员：
// target 是超级管理员，并且操作之后它将不再是（被降级、禁用或删除）时，检查还有没有别人。
func protectLastSuperAdmin(ctx context.Context, svcCtx *svc.ServiceContext, target *model.User, removed bool) error {
	if !removed || !isSuperAdmin(target) {
		return nil
	}

	count, err := svcCtx.Users.CountEnabledByRoleCode(ctx, auth.SuperAdminRole)
	if err != nil {
		return err
	}
	if count <= 1 {
		return errorx.New(errorx.CodeHasRelations, "系统至少需要保留一个启用的超级管理员")
	}
	return nil
}

// validateMenu 校验菜单的各个字段，并按类型清理不该有的字段，menu 会被就地修改。
// selfID 是被修改菜单自己的 ID，新增时传 0。
func validateMenu(ctx context.Context, svcCtx *svc.ServiceContext, menu *model.Menu, selfID uint64) error {
	name, err := validateName(menu.Name, "菜单名称")
	if err != nil {
		return err
	}
	menu.Name = name

	if menu.ParentID == selfID {
		return errorx.New(errorx.CodeInvalidParam, "上级菜单不能是自己")
	}

	// 上级只能是目录或菜单，不能把节点挂到按钮下面
	var parent *model.Menu
	if menu.ParentID != 0 {
		parent, err = svcCtx.Menus.FindById(ctx, menu.ParentID)
		if err != nil {
			return err
		}
		if parent.Type == model.MenuTypeButton {
			return errorx.New(errorx.CodeInvalidParam, "上级菜单不能是按钮")
		}
	}

	switch menu.Type {
	case model.MenuTypeDir:
		if menu.Path == "" {
			return errorx.New(errorx.CodeInvalidParam, "目录必须填写路由地址")
		}
		menu.Component, menu.Permission = "", ""
	case model.MenuTypeMenu:
		if menu.Path == "" || menu.Component == "" {
			return errorx.New(errorx.CodeInvalidParam, "菜单必须填写路由地址和组件路径")
		}
	case model.MenuTypeButton:
		if parent == nil {
			return errorx.New(errorx.CodeInvalidParam, "按钮必须挂在目录或菜单下面")
		}
		if menu.Permission == "" {
			return errorx.New(errorx.CodeInvalidParam, "按钮必须填写权限码")
		}
		menu.Path, menu.Component, menu.Icon = "", "", ""
	default:
		return errorx.Newf(errorx.CodeInvalidParam, "非法的菜单类型：%d", menu.Type)
	}

	// 权限码全系统唯一，前后端靠它对应到同一个操作
	if menu.Permission != "" {
		if err := validatePermission(menu.Permission); err != nil {
			return err
		}
		exists, err := svcCtx.Menus.ExistsPermission(ctx, menu.Permission, selfID)
		if err != nil {
			return err
		}
		if exists {
			return errorx.Newf(errorx.CodeAlreadyExists, "权限码 %s 已经被其它菜单使用", menu.Permission)
		}
	}

	menu.Status = normalizeStatus(menu.Status)
	return nil
}

// wouldCycle 判断把 menuID 挂到 ancestorID 下面会不会成环：
// 沿 ancestorID 一路往上找祖先，中途遇到 menuID 就说明 menuID 是它的祖先。
func wouldCycle(ctx context.Context, svcCtx *svc.ServiceContext, menuID, ancestorID uint64) (bool, error) {
	current := ancestorID
	for range maxMenuDepth {
		if current == 0 {
			return false, nil
		}
		if current == menuID {
			return true, nil
		}

		menu, err := svcCtx.Menus.FindById(ctx, current)
		if err != nil {
			return false, err
		}
		current = menu.ParentID
	}
	// 超过最大层级还没走到根，按数据异常处理
	return true, nil
}
