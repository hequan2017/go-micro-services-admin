#!/usr/bin/env bash
# go-micro-services-admin 后端冒烟测试
#
# 对着运行中的 admin-api 把主要流程走一遍：登录、RBAC 权限、增删改查、错误码、登出失效。
# 依赖 bash 和 curl；请在三个服务都启动之后执行，默认账号 admin / 123456。
#
#   bash scripts/smoke.sh                      # 测试 http://127.0.0.1:8888
#   BASE=http://127.0.0.1:8888/api/v1 bash scripts/smoke.sh
#
# 会新建一个角色和一个用户做权限测试，结束时清理掉。

set -u

BASE=${BASE:-http://127.0.0.1:8888/api/v1}
ADMIN_USER=${ADMIN_USER:-admin}
ADMIN_PASS=${ADMIN_PASS:-123456}
JSON='Content-Type: application/json'

PASS=0
FAIL=0

# call <用例名> <期望 HTTP 状态码> <期望业务码> <curl 参数...>
# 业务码传 "-" 表示不检查。响应体统一是 {code, msg, data}。
call() {
  local name="$1" want_http="$2" want_code="$3"
  shift 3

  local out http body code
  out=$(curl -s -m 10 -w $'\n%{http_code}' "$@")
  http=${out##*$'\n'}
  body=${out%$'\n'*}
  code=$(printf '%s' "$body" | sed -nE 's/.*"code":([0-9]+).*/\1/p' | head -1)

  local ok=1
  [ "$http" = "$want_http" ] || ok=0
  [ "$want_code" = "-" ] || [ "$code" = "$want_code" ] || ok=0

  if [ "$ok" = 1 ]; then
    PASS=$((PASS + 1))
    printf 'ok    %s\n' "$name"
  else
    FAIL=$((FAIL + 1))
    printf 'FAIL  %s\n      期望 HTTP %s code %s，实际 HTTP %s code %s\n      响应: %s\n' \
      "$name" "$want_http" "$want_code" "$http" "$code" "$(printf '%s' "$body" | cut -c1-200)"
  fi
}

# login <用户名> <密码>：输出 token，失败时输出空串
login() {
  curl -s -m 10 -X POST "$BASE/auth/login" -H "$JSON" \
    -d "{\"username\":\"$1\",\"password\":\"$2\"}" |
    sed -nE 's/.*"token":"([^"]+)".*/\1/p'
}

echo "== 目标：$BASE"

echo "-- 认证"
call "未登录访问用户列表"           401 40100 "$BASE/users"
call "伪造 token 访问"              401 40100 "$BASE/users" -H 'Authorization: Bearer not-a-token'
call "密码错误登录"                 400 40001 -X POST "$BASE/auth/login" -H "$JSON" -d "{\"username\":\"$ADMIN_USER\",\"password\":\"wrong-pass\"}"
call "不存在的用户登录"             400 40001 -X POST "$BASE/auth/login" -H "$JSON" -d '{"username":"no-such-user","password":"whatever"}'
call "登录缺少用户名"               400 40000 -X POST "$BASE/auth/login" -H "$JSON" -d '{"password":"123456"}'

TOKEN=$(login "$ADMIN_USER" "$ADMIN_PASS")
if [ -z "$TOKEN" ]; then
  echo "登录失败，请确认服务已启动且账号密码正确：$ADMIN_USER / $ADMIN_PASS"
  exit 1
fi
ADMIN="Authorization: Bearer $TOKEN"

# 按编码 / 用户名查找测试数据的 ID，只匹配 ASCII 字段，避免受终端编码影响
find_role_id() {
  curl -s -m 10 "$BASE/roles?keyword=smoke_tester" -H "$ADMIN" |
    sed -nE 's/.*"id":([0-9]+),"name":"[^"]*","code":"smoke_tester".*/\1/p' | head -1
}
find_user_id() {
  curl -s -m 10 "$BASE/users?keyword=smoke_user" -H "$ADMIN" |
    sed -nE 's/.*"id":([0-9]+),"username":"smoke_user".*/\1/p' | head -1
}

# 上次中断可能留下测试数据，先清掉，保证脚本可以重复执行
LEFTOVER_ROLE=$(find_role_id)
LEFTOVER_USER=$(find_user_id)
[ -n "$LEFTOVER_USER" ] && call "清理残留的测试用户" 200 0 -X DELETE "$BASE/users/$LEFTOVER_USER" -H "$ADMIN"
[ -n "$LEFTOVER_ROLE" ] && call "清理残留的测试角色" 200 0 -X DELETE "$BASE/roles/$LEFTOVER_ROLE" -H "$ADMIN"

call "登录后取当前用户信息"         200 0 "$BASE/auth/profile" -H "$ADMIN"

echo "-- 超级管理员：各模块增删改查"
call "用户列表(分页 + 筛选)"        200 0 "$BASE/users?page=1&pageSize=2&keyword=admin" -H "$ADMIN"
call "用户列表(状态筛选)"           200 0 "$BASE/users?status=1" -H "$ADMIN"
call "用户详情"                     200 0 "$BASE/users/1" -H "$ADMIN"
call "用户不存在"                   404 40400 "$BASE/users/999999" -H "$ADMIN"
call "路径参数类型错误"             400 40000 "$BASE/users/abc" -H "$ADMIN"
call "角色列表"                     200 0 "$BASE/roles" -H "$ADMIN"
call "菜单树"                       200 0 "$BASE/menus" -H "$ADMIN"
call "文章列表(经 example.rpc)"      200 0 "$BASE/articles?page=1&pageSize=2" -H "$ADMIN"
call "新增角色"                     200 0 -X POST "$BASE/roles" -H "$ADMIN" -H "$JSON" -d '{"name":"冒烟测试角色","code":"smoke_tester","status":1,"sort":99}'
call "角色编码重复"                 400 40003 -X POST "$BASE/roles" -H "$ADMIN" -H "$JSON" -d '{"name":"重复角色","code":"smoke_tester"}'
call "角色编码不合法"               400 40000 -X POST "$BASE/roles" -H "$ADMIN" -H "$JSON" -d '{"name":"非法编码","code":"Bad Code"}'
call "菜单下有子节点不能删除"       400 40004 -X DELETE "$BASE/menus/2" -H "$ADMIN"
call "内置角色不能删除"             400 40000 -X DELETE "$BASE/roles/1" -H "$ADMIN"
call "不能删除当前登录账号"         400 40000 -X DELETE "$BASE/users/1" -H "$ADMIN"

ROLE_ID=$(find_role_id)
if [ -z "$ROLE_ID" ]; then
  echo "新建的角色没有查到，后面的用例无法继续"
  exit 1
fi
# 角色只绑定"首页 / 系统管理 / 用户管理"三个节点：能看用户列表，但没有按钮权限，也看不到角色管理
call "分配菜单权限"                 200 0 -X PUT "$BASE/roles/$ROLE_ID/menus" -H "$ADMIN" -H "$JSON" -d '{"menuIds":[1,2,3]}'
call "角色详情回显菜单"             200 0 "$BASE/roles/$ROLE_ID" -H "$ADMIN"

call "新增用户(用户名不合法)"       400 40000 -X POST "$BASE/users" -H "$ADMIN" -H "$JSON" -d '{"username":"a","password":"123456","nickname":"x"}'
call "新增用户(密码太短)"           400 40000 -X POST "$BASE/users" -H "$ADMIN" -H "$JSON" -d '{"username":"smoke_user","password":"123","nickname":"x"}'
call "新增用户(角色不存在)"         400 40000 -X POST "$BASE/users" -H "$ADMIN" -H "$JSON" -d '{"username":"smoke_user","password":"123456","nickname":"x","roleIds":[999999]}'
call "新增用户并绑定角色"           200 0 -X POST "$BASE/users" -H "$ADMIN" -H "$JSON" -d "{\"username\":\"smoke_user\",\"password\":\"123456\",\"nickname\":\"冒烟测试用户\",\"roleIds\":[$ROLE_ID]}"
call "用户名重复"                   400 40003 -X POST "$BASE/users" -H "$ADMIN" -H "$JSON" -d '{"username":"smoke_user","password":"123456","nickname":"x"}'

USER_ID=$(find_user_id)
if [ -z "$USER_ID" ]; then
  echo "新建的用户没有查到，后面的用例无法继续"
  exit 1
fi
call "修改用户"                     200 0 -X PUT "$BASE/users/$USER_ID" -H "$ADMIN" -H "$JSON" -d "{\"nickname\":\"冒烟测试用户-改\",\"email\":\"smoke@example.com\",\"roleIds\":[$ROLE_ID]}"

echo "-- 按钮级权限"
call "重置用户密码"     200 0 -X PUT "$BASE/users/$USER_ID/password" -H "$ADMIN" -H "$JSON" -d '{"password":"Smoke@2026"}'
USER_TOKEN=$(login smoke_user 'Smoke@2026')
USER="Authorization: Bearer $USER_TOKEN"
call "普通用户取当前用户信息"       200 0 "$BASE/auth/profile" -H "$USER"
call "普通用户访问有权限的用户列表"  200 0 "$BASE/users" -H "$USER"
call "普通用户访问无权限的角色列表"  403 40300 "$BASE/roles" -H "$USER"
call "普通用户不能新增用户"         403 40300 -X POST "$BASE/users" -H "$USER" -H "$JSON" -d '{"username":"should_fail","password":"123456","nickname":"x"}'
call "普通用户不能重置别人密码"      403 40300 -X PUT "$BASE/users/1/password" -H "$USER" -H "$JSON" -d '{"password":"Hacked@2026"}'

echo "-- 会话管理"
call "禁用用户"                     200 0 -X PUT "$BASE/users/$USER_ID/status" -H "$ADMIN" -H "$JSON" -d '{"status":0}'
call "被禁用的用户 token 立即失效"   401 40100 "$BASE/users" -H "$USER"
call "被禁用的用户不能登录"          400 40002 -X POST "$BASE/auth/login" -H "$JSON" -d '{"username":"smoke_user","password":"Smoke@2026"}'
call "重新启用用户"                 200 0 -X PUT "$BASE/users/$USER_ID/status" -H "$ADMIN" -H "$JSON" -d '{"status":1}'
USER_TOKEN=$(login smoke_user 'Smoke@2026')
USER="Authorization: Bearer $USER_TOKEN"
call "登出"                         200 0 -X POST "$BASE/auth/logout" -H "$USER"
call "登出后 token 失效"            401 40100 "$BASE/users" -H "$USER"

echo "-- 清理测试数据"
call "删除测试用户"                 200 0 -X DELETE "$BASE/users/$USER_ID" -H "$ADMIN"
call "删除测试角色"                 200 0 -X DELETE "$BASE/roles/$ROLE_ID" -H "$ADMIN"
call "删除不存在的测试角色"         404 40400 -X DELETE "$BASE/roles/999999" -H "$ADMIN"

echo
echo "通过 $PASS 项，失败 $FAIL 项"
[ "$FAIL" = 0 ]
