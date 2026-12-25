package systemlogic

import (
	"context"
	"errors"
	"net/mail"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/hequan2017/go-micro-services-admin/common/auth"
	"github.com/hequan2017/go-micro-services-admin/common/ctxdata"
	"github.com/hequan2017/go-micro-services-admin/common/errorx"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/model"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/svc"
)

var (
	usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_]{3,32}$`)
	roleCodePattern = regexp.MustCompile(`^[a-z][a-z0-9_]{1,31}$`)
	// 权限码形如 system:user:create
	permissionPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*(?::[a-z][a-z0-9_]*)+$`)
	// 手机号：数字，可以带国际区号的 + 和分隔用的 -
	mobilePattern = regexp.MustCompile(`^\+?[0-9][0-9-]{4,31}$`)
	// 密码：6 到 32 个可见 ASCII 字符（字母、数字、符号），不能有空格。
	// 限成 ASCII 是因为 bcrypt 只取前 72 字节，中文这类多字节字符会被悄悄截掉；
	// 这样前后端都按字符数计算长度，规则完全一致。
	passwordPattern = regexp.MustCompile(`^[\x21-\x7E]{6,32}$`)
	// 字典编码：小写字母开头，2 到 64 位小写字母、数字、下划线，例如 sys_user_status
	dictCodePattern = regexp.MustCompile(`^[a-z][a-z0-9_]{1,63}$`)
	// 字典键值：字母、数字、下划线、短横线、点、冒号，不能有空白。限成这些字符是因为它常被当作标识符用
	dictValuePattern = regexp.MustCompile(`^[A-Za-z0-9_\-.:]{1,64}$`)
)

const (
	minPasswordLength = 6
	maxPasswordLength = 32
	// maxNameLength 是名称类字段的最大长度（字符数），与表结构 varchar(64) 对应
	maxNameLength = 64
	// 下面几个是可选文本字段的最大长度（字符数），与表结构的列宽对应。
	// 不校验的话，超长的值要到写库时才会报错，调用方拿到的是 500
	maxEmailLength    = 128
	maxMobileLength   = 32
	maxAvatarLength   = 255
	maxRemarkLength   = 255
	maxMenuPathLength = 128
	maxIconLength     = 64
	// maxMenuDepth 是菜单树允许的最大层级，沿着上级往上找祖先时用来防止数据成环
	maxMenuDepth = 32
	// maxDictCodes 是取字典数据时一次最多能带多少个字典编码
	maxDictCodes = 50
)

func validateUsername(username string) error {
	if !usernamePattern.MatchString(username) {
		return errorx.Newf(errorx.CodeInvalidParam, "用户名只能是 3 到 32 位的字母、数字或下划线")
	}
	return nil
}

func validatePassword(password string) error {
	if !passwordPattern.MatchString(password) {
		return errorx.Newf(errorx.CodeInvalidParam, "密码必须是 %d 到 %d 位的字母、数字或符号，不能包含空格",
			minPasswordLength, maxPasswordLength)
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

// validateOptionalText 去掉首尾空白并校验一个可选的文本字段，返回处理后的值。可以为空。
func validateOptionalText(text, label string, maxLength int) (string, error) {
	text = strings.TrimSpace(text)
	if length := utf8.RuneCountInString(text); length > maxLength {
		return "", errorx.Newf(errorx.CodeInvalidParam, "%s不能超过 %d 个字符", label, maxLength)
	}
	return text, nil
}

// validateEmail 校验可选的邮箱，返回处理后的值。
func validateEmail(email string) (string, error) {
	email, err := validateOptionalText(email, "邮箱", maxEmailLength)
	if err != nil || email == "" {
		return email, err
	}
	// ParseAddress 能解析出显示名（"张三 <a@b.com>"），这里只接受纯粹的地址
	if addr, err := mail.ParseAddress(email); err != nil || addr.Address != email {
		return "", errorx.New(errorx.CodeInvalidParam, "邮箱格式不正确")
	}
	return email, nil
}

// validateMobile 校验可选的手机号，返回处理后的值。
func validateMobile(mobile string) (string, error) {
	mobile, err := validateOptionalText(mobile, "手机号", maxMobileLength)
	if err != nil || mobile == "" {
		return mobile, err
	}
	if !mobilePattern.MatchString(mobile) {
		return "", errorx.New(errorx.CodeInvalidParam, "手机号只能包含数字，可以以 + 开头")
	}
	return mobile, nil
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

func validateDictCode(code string) error {
	if !dictCodePattern.MatchString(code) {
		return errorx.New(errorx.CodeInvalidParam, "字典编码只能是小写字母开头的 2 到 64 位小写字母、数字或下划线")
	}
	return nil
}

// dictTagTypes 是字典项允许的标签样式，和前端 el-tag 的 type 一致；空字符串表示显示成普通文字
var dictTagTypes = []string{"", "primary", "success", "info", "warning", "danger"}

// validateDictItem 校验字典项的各个字段并去掉首尾空白，item 会被就地修改。
func validateDictItem(item *model.DictItem) error {
	label, err := validateName(item.Label, "显示名称")
	if err != nil {
		return err
	}
	item.Label = label

	item.Value = strings.TrimSpace(item.Value)
	if !dictValuePattern.MatchString(item.Value) {
		return errorx.New(errorx.CodeInvalidParam, "键值只能是 1 到 64 位的字母、数字、下划线、短横线、点或冒号，不能有空格")
	}
	if !slices.Contains(dictTagTypes, item.TagType) {
		return errorx.New(errorx.CodeInvalidParam, "标签样式只能是 primary、success、info、warning、danger，或者留空")
	}
	remark, err := validateOptionalText(item.Remark, "备注", maxRemarkLength)
	if err != nil {
		return err
	}
	item.Remark = remark
	item.Status = normalizeStatus(item.Status)
	return nil
}

// requireDictType 确认字典类型存在。不存在时返回参数错误，而不是"记录不存在"：
// 多半是编码写错了，或者这个字典已经被别人删掉了。
func requireDictType(ctx context.Context, svcCtx *svc.ServiceContext, code string) error {
	_, err := svcCtx.DictTypes.FindByCode(ctx, code)
	if errors.Is(err, errorx.ErrNotFound) {
		return errorx.New(errorx.CodeInvalidParam, "字典不存在，请刷新后重试")
	}
	return err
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
// 统计时不算 target 自己：它可能是已禁用的，这时只要还有一个启用的超级管理员就该放行。
//
// 这里是写入前的检查，只为给出清楚的错误；并发时的兜底在 model 的写入事务里。
func protectLastSuperAdmin(ctx context.Context, svcCtx *svc.ServiceContext, target *model.User, removed bool) error {
	if !removed || !isSuperAdmin(target) {
		return nil
	}

	count, err := svcCtx.Users.CountEnabledByRoleCode(ctx, auth.SuperAdminRole, target.ID)
	if err != nil {
		return err
	}
	if count == 0 {
		return model.ErrLastSuperAdmin
	}
	return nil
}

// errSuperAdminOnly 在非超级管理员去动超级管理员相关的东西时返回。
var errSuperAdminOnly = errorx.New(errorx.CodeForbidden, "只有超级管理员才能进行这个操作")

// requireSuperAdmin 在一次操作涉及超级管理员时，要求调用方自己也是超级管理员：
// 把超级管理员角色分配给别人、修改超级管理员的资料和密码、启停或删除超级管理员、改动内置角色。
// 不加这个限制的话，只有"用户管理"权限的人给自己加上超级管理员角色，就绕过了所有权限码。
// involved 为 false 时什么都不做。
func requireSuperAdmin(ctx context.Context, svcCtx *svc.ServiceContext, involved bool) error {
	if !involved {
		return nil
	}
	callerID := ctxdata.UserID(ctx)
	if callerID == 0 {
		return errSuperAdminOnly
	}
	codes, err := svcCtx.Users.FindRoleCodes(ctx, callerID)
	if err != nil {
		return err
	}
	if !slices.Contains(codes, auth.SuperAdminRole) {
		return errSuperAdminOnly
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

	// 新建时 selfID 是 0，和顶级菜单的 ParentID 一样，不能直接比，否则顶级菜单永远建不出来
	if selfID != 0 && menu.ParentID == selfID {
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

	if length := utf8.RuneCountInString(menu.Path); length > maxMenuPathLength {
		return errorx.Newf(errorx.CodeInvalidParam, "路由地址不能超过 %d 个字符", maxMenuPathLength)
	}
	if length := utf8.RuneCountInString(menu.Component); length > maxMenuPathLength {
		return errorx.Newf(errorx.CodeInvalidParam, "组件路径不能超过 %d 个字符", maxMenuPathLength)
	}
	if length := utf8.RuneCountInString(menu.Icon); length > maxIconLength {
		return errorx.Newf(errorx.CodeInvalidParam, "图标名称不能超过 %d 个字符", maxIconLength)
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

	// 同一个上级下路由地址不能重复：前端按它注册路由，重了的话侧边栏点进去会是另一个页面
	if menu.Path != "" {
		exists, err := svcCtx.Menus.ExistsPath(ctx, menu.ParentID, menu.Path, selfID)
		if err != nil {
			return err
		}
		if exists {
			return errorx.Newf(errorx.CodeAlreadyExists, "同一个上级下已经有路由地址为 %s 的菜单", menu.Path)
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
