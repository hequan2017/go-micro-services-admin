/**
 * 表单校验用的规则，和后端 rpc/system/internal/logic/system/validate.go 保持一致。
 * 前端校验只是为了及时提示，真正的校验在后端。
 */

// 密码：6 到 32 个可见 ASCII 字符，不能有空格。
// 后端按字节算长度，限成 ASCII 之后两边才算得一样
export const PASSWORD_PATTERN = /^[\x21-\x7E]{6,32}$/
export const PASSWORD_MESSAGE = '密码必须是 6 到 32 位的字母、数字或符号，不能包含空格'

// 手机号：数字，可以带国际区号的 + 和分隔用的 -
export const MOBILE_PATTERN = /^\+?[0-9][0-9-]{4,31}$/
export const MOBILE_MESSAGE = '手机号只能包含数字，可以以 + 开头'
