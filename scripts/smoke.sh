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

# expect_contains <用例名> <期望响应体里包含的内容> <curl 参数...>：要求 HTTP 200，并且响应体里包含某段内容
expect_contains() {
  local name="$1" want="$2"
  shift 2

  local out http body
  out=$(curl -s -m 10 -w $'\n%{http_code}' "$@")
  http=${out##*$'\n'}
  body=${out%$'\n'*}

  if [ "$http" = "200" ] && printf '%s' "$body" | grep -qF -e "$want"; then
    PASS=$((PASS + 1))
    printf 'ok    %s\n' "$name"
  else
    FAIL=$((FAIL + 1))
    printf 'FAIL  %s\n      期望 HTTP 200 且响应里包含 %s，实际 HTTP %s\n      响应: %s\n' \
      "$name" "$want" "$http" "$(printf '%s' "$body" | cut -c1-200)"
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
  # 只提示用户名，不把密码打到输出里
  echo "登录失败，请确认服务已启动且账号密码正确：$ADMIN_USER"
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
LEFTOVER_OFF_USER=$(curl -s -m 10 "$BASE/users?keyword=smoke_off" -H "$ADMIN" | sed -nE 's/.*"id":([0-9]+),"username":"smoke_off".*/\1/p' | head -1)
[ -n "$LEFTOVER_OFF_USER" ] && call "清理残留的禁用测试用户" 200 0 -X DELETE "$BASE/users/$LEFTOVER_OFF_USER" -H "$ADMIN"
# 文章标题里没有数字，所以 grep 出来的第一个数字就是 ID
for id in $(curl -s -m 10 "$BASE/articles?keyword=smoke_test_article&pageSize=100" -H "$ADMIN" |
  grep -oE '"id":[0-9]+,"title":"smoke_test_article"' | grep -oE '[0-9]+'); do
  call "清理残留的测试文章" 200 0 -X DELETE "$BASE/articles/$id" -H "$ADMIN"
done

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
call "菜单路由地址重复"             400 40003 -X POST "$BASE/menus" -H "$ADMIN" -H "$JSON" -d '{"name":"重复的目录","path":"/system","type":1}'

# 状态只认 1（发布）和 0（草稿），传别的值按草稿存
ARTICLE_ID=$(curl -s -m 10 -X POST "$BASE/articles" -H "$ADMIN" -H "$JSON" \
  -d '{"title":"smoke_test_article","content":"x","status":7}' | sed -nE 's/.*"id":([0-9]+).*/\1/p' | head -1)
if [ -n "$ARTICLE_ID" ]; then
  expect_contains "不合法的状态按草稿保存" '"status":0' "$BASE/articles/$ARTICLE_ID" -H "$ADMIN"
  call "删除测试文章"               200 0 -X DELETE "$BASE/articles/$ARTICLE_ID" -H "$ADMIN"
else
  FAIL=$((FAIL + 1))
  printf 'FAIL  新增文章(状态值不合法)\n      没有拿到新建文章的 ID\n'
fi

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
call "新增用户(密码带空格)"         400 40000 -X POST "$BASE/users" -H "$ADMIN" -H "$JSON" -d '{"username":"smoke_user","password":"abc 123","nickname":"x"}'
call "新增用户(没有选角色)"         400 40000 -X POST "$BASE/users" -H "$ADMIN" -H "$JSON" -d '{"username":"smoke_user","password":"123456","nickname":"x"}'
call "新增用户(邮箱格式不对)"       400 40000 -X POST "$BASE/users" -H "$ADMIN" -H "$JSON" -d '{"username":"smoke_user","password":"123456","nickname":"x","roleIds":[2],"email":"not-an-email"}'
call "新增用户(备注太长)"           400 40000 -X POST "$BASE/users" -H "$ADMIN" -H "$JSON" -d "{\"username\":\"smoke_user\",\"password\":\"123456\",\"nickname\":\"x\",\"roleIds\":[2],\"remark\":\"$(printf 'x%.0s' $(seq 1 300))\"}"
call "新增用户(角色不存在)"         400 40000 -X POST "$BASE/users" -H "$ADMIN" -H "$JSON" -d '{"username":"smoke_user","password":"123456","nickname":"x","roleIds":[999999]}'
call "新增用户并绑定角色"           200 0 -X POST "$BASE/users" -H "$ADMIN" -H "$JSON" -d "{\"username\":\"smoke_user\",\"password\":\"123456\",\"nickname\":\"冒烟测试用户\",\"roleIds\":[$ROLE_ID]}"
call "用户名重复"                   400 40003 -X POST "$BASE/users" -H "$ADMIN" -H "$JSON" -d '{"username":"smoke_user","password":"123456","nickname":"x","roleIds":[2]}'

USER_ID=$(find_user_id)
if [ -z "$USER_ID" ]; then
  echo "新建的用户没有查到，后面的用例无法继续"
  exit 1
fi
call "修改用户"                     200 0 -X PUT "$BASE/users/$USER_ID" -H "$ADMIN" -H "$JSON" -d "{\"nickname\":\"冒烟测试用户-改\",\"email\":\"smoke@example.com\",\"roleIds\":[$ROLE_ID]}"

# 新增时选"禁用"，存下来就得是禁用。新建时 ID 是自增的，这里从返回里取
OFF_USER_ID=$(curl -s -m 10 -X POST "$BASE/users" -H "$ADMIN" -H "$JSON" \
  -d '{"username":"smoke_off","password":"Smoke@2026","nickname":"禁用的用户","status":0,"roleIds":[2]}' |
  sed -nE 's/.*"id":([0-9]+).*/\1/p' | head -1)
if [ -n "$OFF_USER_ID" ]; then
  expect_contains "新增的禁用用户存的是禁用" '"status":0' "$BASE/users/$OFF_USER_ID" -H "$ADMIN"
  call "被禁用的用户不能登录(新增时就是禁用)" 400 40002 -X POST "$BASE/auth/login" -H "$JSON" -d '{"username":"smoke_off","password":"Smoke@2026"}'
  call "删除禁用的测试用户"         200 0 -X DELETE "$BASE/users/$OFF_USER_ID" -H "$ADMIN"
else
  FAIL=$((FAIL + 1))
  printf 'FAIL  新增禁用用户\n      没有拿到新建用户的 ID\n'
fi

echo "-- 按钮级权限"
call "重置用户密码"     200 0 -X PUT "$BASE/users/$USER_ID/password" -H "$ADMIN" -H "$JSON" -d '{"password":"Smoke@2026"}'
USER_TOKEN=$(login smoke_user 'Smoke@2026')
USER="Authorization: Bearer $USER_TOKEN"
call "普通用户取当前用户信息"       200 0 "$BASE/auth/profile" -H "$USER"
call "普通用户访问有权限的用户列表"  200 0 "$BASE/users" -H "$USER"
call "普通用户访问无权限的角色列表"  403 40300 "$BASE/roles" -H "$USER"
call "普通用户不能新增用户"         403 40300 -X POST "$BASE/users" -H "$USER" -H "$JSON" -d '{"username":"should_fail","password":"123456","nickname":"x"}'
call "普通用户不能重置别人密码"      403 40300 -X PUT "$BASE/users/1/password" -H "$USER" -H "$JSON" -d '{"password":"Hacked@2026"}'

echo "-- 超级管理员这条线：有用户管理权限也不能越过"
# 菜单 ID：1 首页、2 系统管理、3 用户管理，4 新增、5 编辑、7 启停、8 重置密码（见 seed.go）。
# 给这个角色放开用户管理的增改、启停、重置密码，它成了"能管普通用户"的角色
call "给测试角色放开用户管理权限"   200 0 -X PUT "$BASE/roles/$ROLE_ID/menus" -H "$ADMIN" -H "$JSON" -d '{"menuIds":[1,2,3,4,5,7,8]}'
call "普通用户可以修改普通用户"     200 0 -X PUT "$BASE/users/$USER_ID" -H "$USER" -H "$JSON" -d "{\"nickname\":\"冒烟测试用户-自改\",\"roleIds\":[$ROLE_ID]}"
call "普通用户不能重置超级管理员的密码" 403 40300 -X PUT "$BASE/users/1/password" -H "$USER" -H "$JSON" -d '{"password":"Hacked@2026"}'
call "普通用户不能把自己提成超级管理员" 403 40300 -X PUT "$BASE/users/$USER_ID" -H "$USER" -H "$JSON" -d "{\"nickname\":\"x\",\"roleIds\":[1,$ROLE_ID]}"
call "普通用户不能新建超级管理员"   403 40300 -X POST "$BASE/users" -H "$USER" -H "$JSON" -d '{"username":"evil_admin","password":"Evil@2026","nickname":"x","roleIds":[1]}'
call "普通用户不能禁用超级管理员"   403 40300 -X PUT "$BASE/users/1/status" -H "$USER" -H "$JSON" -d '{"status":0}'
call "普通用户不能删除超级管理员"   403 40300 -X DELETE "$BASE/users/1" -H "$USER"
call "普通用户不能改内置角色的菜单" 403 40300 -X PUT "$BASE/roles/1/menus" -H "$USER" -H "$JSON" -d '{"menuIds":[1]}'
# 上面这些都是 403，内置的管理员要原封不动：还启着，角色也还是超级管理员（角色 ID 为 1）
expect_contains "超级管理员没有被改动" '"status":1' "$BASE/users/1" -H "$ADMIN"
expect_contains "超级管理员仍然拥有内置角色" '"roleIds":[1]' "$BASE/users/1" -H "$ADMIN"
call "用原来的密码还能登录"         200 0 -X POST "$BASE/auth/login" -H "$JSON" -d "{\"username\":\"$ADMIN_USER\",\"password\":\"$ADMIN_PASS\"}"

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
