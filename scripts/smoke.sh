#!/usr/bin/env bash
# go-micro-services-admin 后端冒烟测试
#
# 对着运行中的 admin-api 把主要流程走一遍：健康检查、登录保护、RBAC 权限、增删改查、个人中心、操作日志、字典、错误码、登出失效。
# 依赖 bash 和 curl；请在三个服务都启动之后执行，默认账号 admin / 123456。
#
#   bash scripts/smoke.sh                      # 测试 http://127.0.0.1:8888
#   BASE=http://127.0.0.1:8888/api/v1 bash scripts/smoke.sh
#
# 会新建一个角色、一个用户和一个字典做测试，结束时清理掉；另外用内置的演示账号 demo（访客角色）检查一遍。
#
# 请求体里的中文写成 JSON 的 \uXXXX 转义，原话写在旁边的注释里。原因是 Windows 上的 curl.exe
# 是原生程序，命令行参数里的中文会被按系统代码页转换，发出去的就不是 UTF-8 了，存进库的是乱码
# （Linux、macOS 上没有这个问题）。断言时期望的内容由 grep 逐字节比较，可以照常写中文。

set -u

BASE=${BASE:-http://127.0.0.1:8888/api/v1}
ADMIN_USER=${ADMIN_USER:-admin}
ADMIN_PASS=${ADMIN_PASS:-123456}
JSON='Content-Type: application/json'
# 操作日志是异步落库的，最多晚一两秒。检查日志时只看这次运行期间产生的
LOG_START=$(( $(date +%s) - 60 ))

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
  # 取最外层的业务码。data 里可能还有别的 code 字段（比如操作日志自己的业务码），所以要取第一个
  code=$(printf '%s' "$body" | grep -oE '"code":[0-9]+' | head -1 | cut -d: -f2)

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

# expect_not_contains <用例名> <不希望响应体里出现的内容> <curl 参数...>：要求 HTTP 200，并且响应体里不包含某段内容
expect_not_contains() {
  local name="$1" unwanted="$2"
  shift 2

  local out http body
  out=$(curl -s -m 10 -w $'\n%{http_code}' "$@")
  http=${out##*$'\n'}
  body=${out%$'\n'*}

  if [ "$http" = "200" ] && ! printf '%s' "$body" | grep -qF -e "$unwanted"; then
    PASS=$((PASS + 1))
    printf 'ok    %s\n' "$name"
  else
    FAIL=$((FAIL + 1))
    printf 'FAIL  %s\n      期望 HTTP 200 且响应里不包含 %s，实际 HTTP %s\n      响应: %s\n' \
      "$name" "$unwanted" "$http" "$(printf '%s' "$body" | cut -c1-200)"
  fi
}

# login <用户名> <密码>：输出 token，失败时输出空串
login() {
  curl -s -m 10 -X POST "$BASE/auth/login" -H "$JSON" \
    -d "{\"username\":\"$1\",\"password\":\"$2\"}" |
    sed -nE 's/.*"token":"([^"]+)".*/\1/p'
}

echo "== 目标：$BASE"

# 健康检查不带 /api/v1 前缀
ROOT=${BASE%/api/v1}

echo "-- 健康检查"
# 两个探针都不需要登录。就绪探针要等 Redis 和两个 RPC 服务都连上才返回 200
expect_contains "存活探针" '"status":"up"' "$ROOT/healthz"
expect_contains "就绪探针" '"status":"up"' "$ROOT/readyz"

echo "-- 认证"
call "未登录访问用户列表"           401 40100 "$BASE/users"
call "伪造 token 访问"              401 40100 "$BASE/users" -H 'Authorization: Bearer not-a-token'
call "伪造 token 写数据"            401 40100 -X POST "$BASE/users" -H 'Authorization: Bearer not-a-token' -H "$JSON" -d '{"marker":"not-a-token"}'
call "未登录访问首页统计"           401 40100 "$BASE/dashboard/summary"
call "未登录访问操作日志"           401 40100 "$BASE/logs"
call "密码错误登录"                 400 40001 -X POST "$BASE/auth/login" -H "$JSON" -d "{\"username\":\"$ADMIN_USER\",\"password\":\"wrong-pass\"}"
# 不存在的用户名每次换一个：它的失败次数同样会被计入，连续跑几次就会被锁定
MISSING_USER="smoke_missing_$(date +%s)"
call "不存在的用户登录"             400 40001 -X POST "$BASE/auth/login" -H "$JSON" \
  -d "{\"username\":\"$MISSING_USER\",\"password\":\"whatever\"}"
call "登录缺少用户名"               400 40000 -X POST "$BASE/auth/login" -H "$JSON" -d '{"password":"123456"}'
call "用户名格式不合法"             400 40001 -X POST "$BASE/auth/login" -H "$JSON" -d '{"username":"bad name!","password":"123456"}'

# 登录保护：同一个用户名连续失败 5 次后被锁定 15 分钟。
# 用一个每次运行都不一样的用户名，免得把 admin 锁住，也不受上一次运行的影响
LOCK_USER="smoke_lock_$(date +%s)"
for i in 1 2 3 4; do
  call "登录失败第 $i 次，还没有锁定" 400 40001 -X POST "$BASE/auth/login" -H "$JSON" \
    -d "{\"username\":\"$LOCK_USER\",\"password\":\"wrong-pass\"}"
done
call "第 5 次失败的这一次仍是密码错误" 400 40001 -X POST "$BASE/auth/login" -H "$JSON" \
  -d "{\"username\":\"$LOCK_USER\",\"password\":\"wrong-pass\"}"
call "失败 5 次后被锁定"             429 42900 -X POST "$BASE/auth/login" -H "$JSON" \
  -d "{\"username\":\"$LOCK_USER\",\"password\":\"wrong-pass\"}"
# 用户名不区分大小写，换个写法不能绕过锁定
call "锁定期间换个大小写也被锁定"    429 42900 -X POST "$BASE/auth/login" -H "$JSON" \
  -d "{\"username\":\"${LOCK_USER^^}\",\"password\":\"wrong-pass\"}"
call "锁定不影响别的用户名"          400 40001 -X POST "$BASE/auth/login" -H "$JSON" \
  -d "{\"username\":\"${MISSING_USER}_b\",\"password\":\"whatever\"}"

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
call "首页统计(经两个 RPC + Redis)"  200 0 "$BASE/dashboard/summary" -H "$ADMIN"
call "清理操作日志要指定时间"       400 40000 -X DELETE "$BASE/logs" -H "$ADMIN" -H "$JSON" -d '{}'
call "用户列表(分页 + 筛选)"        200 0 "$BASE/users?page=1&pageSize=2&keyword=admin" -H "$ADMIN"
call "用户列表(状态筛选)"           200 0 "$BASE/users?status=1" -H "$ADMIN"
call "用户详情"                     200 0 "$BASE/users/1" -H "$ADMIN"
call "用户不存在"                   404 40400 "$BASE/users/999999" -H "$ADMIN"
call "路径参数类型错误"             400 40000 "$BASE/users/abc" -H "$ADMIN"
call "角色列表"                     200 0 "$BASE/roles" -H "$ADMIN"
call "菜单树"                       200 0 "$BASE/menus" -H "$ADMIN"
call "文章列表(经 example.rpc)"      200 0 "$BASE/articles?page=1&pageSize=2" -H "$ADMIN"
call "新增角色"                     200 0 -X POST "$BASE/roles" -H "$ADMIN" -H "$JSON" -d '{"name":"\u5192\u70df\u6d4b\u8bd5\u89d2\u8272","code":"smoke_tester","status":1,"sort":99}'   # 冒烟测试角色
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
call "新增用户并绑定角色"           200 0 -X POST "$BASE/users" -H "$ADMIN" -H "$JSON" -d "{\"username\":\"smoke_user\",\"password\":\"123456\",\"nickname\":\"\u5192\u70df\u6d4b\u8bd5\u7528\u6237\",\"roleIds\":[$ROLE_ID]}"   # 冒烟测试用户
call "用户名重复"                   400 40003 -X POST "$BASE/users" -H "$ADMIN" -H "$JSON" -d '{"username":"smoke_user","password":"123456","nickname":"x","roleIds":[2]}'

USER_ID=$(find_user_id)
if [ -z "$USER_ID" ]; then
  echo "新建的用户没有查到，后面的用例无法继续"
  exit 1
fi
call "修改用户"                     200 0 -X PUT "$BASE/users/$USER_ID" -H "$ADMIN" -H "$JSON" -d "{\"nickname\":\"\u5192\u70df\u6d4b\u8bd5\u7528\u6237-\u6539\",\"email\":\"smoke@example.com\",\"roleIds\":[$ROLE_ID]}"   # 冒烟测试用户-改

# 新增时选"禁用"，存下来就得是禁用。新建时 ID 是自增的，这里从返回里取
OFF_USER_ID=$(curl -s -m 10 -X POST "$BASE/users" -H "$ADMIN" -H "$JSON" \
  -d '{"username":"smoke_off","password":"Smoke@2026","nickname":"\u7981\u7528\u7684\u7528\u6237","status":0,"roleIds":[2]}' |   # 禁用的用户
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

echo "-- 个人中心（改自己的资料和密码，不需要任何权限码）"
call "普通用户取首页统计"           200 0 "$BASE/dashboard/summary" -H "$USER"
call "修改自己的资料"               200 0 -X PUT "$BASE/auth/profile" -H "$USER" -H "$JSON" \
  -d '{"nickname":"\u5192\u70df\u7528\u6237-\u81ea\u5df1\u6539\u7684","email":"self@example.com","mobile":"13800000000"}'   # 冒烟用户-自己改的
expect_contains "改完后昵称生效"     '"nickname":"冒烟用户-自己改的"' "$BASE/auth/profile" -H "$USER"
expect_contains "邮箱和手机一并保存" '"email":"self@example.com"' "$BASE/auth/profile" -H "$USER"
call "昵称不能为空"                 400 40000 -X PUT "$BASE/auth/profile" -H "$USER" -H "$JSON" -d '{"nickname":""}'
call "邮箱格式不对"                 400 40000 -X PUT "$BASE/auth/profile" -H "$USER" -H "$JSON" -d '{"nickname":"x","email":"not-an-email"}'
call "手机号不合法"                 400 40000 -X PUT "$BASE/auth/profile" -H "$USER" -H "$JSON" -d '{"nickname":"x","mobile":"abc"}'
call "改密码时旧密码不对"           400 40000 -X PUT "$BASE/auth/password" -H "$USER" -H "$JSON" \
  -d '{"oldPassword":"wrong-pass","newPassword":"Smoke@2027"}'
call "改密码时新密码不合法"         400 40000 -X PUT "$BASE/auth/password" -H "$USER" -H "$JSON" \
  -d '{"oldPassword":"Smoke@2026","newPassword":"123"}'
call "新密码不能和旧密码相同"       400 40000 -X PUT "$BASE/auth/password" -H "$USER" -H "$JSON" \
  -d '{"oldPassword":"Smoke@2026","newPassword":"Smoke@2026"}'
call "修改自己的密码"               200 0 -X PUT "$BASE/auth/password" -H "$USER" -H "$JSON" \
  -d '{"oldPassword":"Smoke@2026","newPassword":"Smoke@2027"}'
# 改密之后这个用户的全部登录都作废，包括刚才发请求用的这一个
call "改密后旧 token 失效"          401 40100 "$BASE/auth/profile" -H "$USER"
call "旧密码不能再登录"             400 40001 -X POST "$BASE/auth/login" -H "$JSON" \
  -d '{"username":"smoke_user","password":"Smoke@2026"}'
call "用新密码登录"                 200 0 -X POST "$BASE/auth/login" -H "$JSON" \
  -d '{"username":"smoke_user","password":"Smoke@2027"}'
USER_TOKEN=$(login smoke_user 'Smoke@2027')
USER="Authorization: Bearer $USER_TOKEN"

echo "-- 超级管理员这条线：有用户管理权限也不能越过"
# 菜单 ID：1 首页、2 系统管理、3 用户管理，4 新增、5 编辑、7 启停、8 重置密码（见 seed.go）。
# 给这个角色放开用户管理的增改、启停、重置密码，它成了"能管普通用户"的角色
call "给测试角色放开用户管理权限"   200 0 -X PUT "$BASE/roles/$ROLE_ID/menus" -H "$ADMIN" -H "$JSON" -d '{"menuIds":[1,2,3,4,5,7,8]}'
call "普通用户可以修改普通用户"     200 0 -X PUT "$BASE/users/$USER_ID" -H "$USER" -H "$JSON" -d "{\"nickname\":\"\u5192\u70df\u6d4b\u8bd5\u7528\u6237-\u81ea\u6539\",\"roleIds\":[$ROLE_ID]}"   # 冒烟测试用户-自改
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

echo "-- 操作日志"
# 日志在后台攒成一批再落库，最多晚一秒多。只查这次运行期间产生的，不受以前运行的影响
sleep 3
LOGS="$BASE/logs?startTime=$LOG_START&pageSize=100"
# 超级管理员的菜单不走角色绑定：新加的页面不用分配给"超级管理员"角色就能看到
expect_contains "超级管理员的菜单里有操作日志页" '"name":"操作日志"' "$BASE/auth/profile" -H "$ADMIN"
call "普通用户不能查看操作日志"     403 40300 "$BASE/logs" -H "$USER"
call "普通用户不能清理操作日志"     403 40300 -X DELETE "$BASE/logs" -H "$USER" -H "$JSON" -d '{"before":1}'
# 内置的演示账号是访客角色：种子数据不会把只有管理员才看的页面分给它，和 admin 走角色绑定的老逻辑无关
DEMO_TOKEN=$(login demo "$ADMIN_PASS")
call "演示账号登录"                 200 0 -X POST "$BASE/auth/login" -H "$JSON" -d "{\"username\":\"demo\",\"password\":\"$ADMIN_PASS\"}"
DEMO="Authorization: Bearer $DEMO_TOKEN"
expect_not_contains "演示账号的菜单里没有操作日志页" '"name":"操作日志"' "$BASE/auth/profile" -H "$DEMO"
call "演示账号不能查看操作日志"     403 40300 "$BASE/logs" -H "$DEMO"
call "演示账号不能清理操作日志"     403 40300 -X DELETE "$BASE/logs" -H "$DEMO" -H "$JSON" -d '{"before":1}'
# 演示账号的 token 留到下面的"字典"一节接着用，在那里登出
# 清理 1970 年之前的日志：一条也删不掉，但请求是合法的
expect_contains "清理不存在的旧日志" '"deleted":0' -X DELETE "$BASE/logs" -H "$ADMIN" -H "$JSON" -d '{"before":1}'

# 登录失败也记一条：操作人只有尝试的用户名，没有用户 ID；密码在日志里是脱敏的
expect_contains "失败的登录被记进操作日志" "\"userId\":0,\"username\":\"$LOCK_USER\",\"module\":\"auth\",\"name\":\"登录\"" "$LOGS" -H "$ADMIN"
# 日志里的参数是嵌在 JSON 里的 JSON，引号前面带一个反斜杠
expect_contains "日志里的密码是脱敏的" '\"password\":\"***\"' "$LOGS" -H "$ADMIN"
expect_not_contains "日志里没有明文密码(Smoke@2026)" 'Smoke@2026' "$LOGS" -H "$ADMIN"
expect_not_contains "日志里没有明文密码(123456)" '\"password\":\"123456\"' "$LOGS" -H "$ADMIN"
# 成功的和失败的操作都记；上面"普通用户不能删除超级管理员"那一次是 403
expect_contains "成功的操作被记进操作日志" '"module":"role","name":"新增角色"' "$LOGS" -H "$ADMIN"
expect_contains "被拒绝的操作被记进操作日志" '"username":"smoke_user","module":"user","name":"删除用户"' "$LOGS" -H "$ADMIN"
expect_contains "失败原因记在日志里" '"code":40300,"message":"没有操作权限' "$LOGS" -H "$ADMIN"
# 查询不记日志；没通过登录校验的请求也不记
expect_not_contains "查询请求不记日志" '"method":"GET"' "$LOGS" -H "$ADMIN"
expect_not_contains "伪造 token 的请求不记日志" 'not-a-token' "$LOGS" -H "$ADMIN"
# 筛选。响应最外层也有 "code":0，所以判断"有没有成功的记录"要看日志条目自己的字段
expect_not_contains "只看成功时不返回失败的" '"code":40300' "$BASE/logs?startTime=$LOG_START&result=1&pageSize=100" -H "$ADMIN"
expect_contains "只看失败时返回失败的" '"code":40300' "$BASE/logs?startTime=$LOG_START&result=2&pageSize=100" -H "$ADMIN"
expect_not_contains "只看失败时不返回成功的" '"code":0,"message":"ok"' "$BASE/logs?startTime=$LOG_START&result=2&pageSize=100" -H "$ADMIN"
expect_not_contains "按模块筛选时不返回别的模块" '"module":"user"' "$BASE/logs?startTime=$LOG_START&module=auth&pageSize=100" -H "$ADMIN"
expect_contains "按用户名筛选" "\"username\":\"$LOCK_USER\"" "$BASE/logs?startTime=$LOG_START&keyword=$LOCK_USER" -H "$ADMIN"
expect_not_contains "按用户名筛选时不返回别人的" '"username":"smoke_user"' "$BASE/logs?startTime=$LOG_START&keyword=$LOCK_USER" -H "$ADMIN"
expect_not_contains "按时间筛选时不返回之前的" "\"username\":\"$LOCK_USER\"" "$BASE/logs?startTime=$((LOG_START + 600))&pageSize=100" -H "$ADMIN"
call "操作日志按时间倒序分页"       200 0 "$BASE/logs?page=1&pageSize=2" -H "$ADMIN"

echo "-- 字典"
# 字典类型和字典项的增删改查。/dict/data 是页面渲染时取数据用的，登录就能调；管理类的接口要权限码
# 清掉一个字典连同它的字典项。上次中断可能留下测试数据，先清一次，保证脚本可以重复执行
purge_dict() {
  for item in $(curl -s -m 10 "$BASE/dict/items?typeCode=$1" -H "$ADMIN" | grep -oE '"id":[0-9]+' | grep -oE '[0-9]+'); do
    curl -s -m 10 -X DELETE "$BASE/dict/items/$item" -H "$ADMIN" >/dev/null
  done
  for type in $(curl -s -m 10 "$BASE/dict/types?keyword=$1&pageSize=100" -H "$ADMIN" |
    grep -oE "\"id\":[0-9]+,\"code\":\"$1\"" | grep -oE '[0-9]+'); do
    curl -s -m 10 -X DELETE "$BASE/dict/types/$type" -H "$ADMIN" >/dev/null
  done
}
# expect_eq <用例名> <期望值> <实际值>：两个字符串必须完全相同
expect_eq() {
  if [ "$2" = "$3" ]; then
    PASS=$((PASS + 1))
    printf 'ok    %s\n' "$1"
  else
    FAIL=$((FAIL + 1))
    printf 'FAIL  %s\n      期望 %s\n      实际 %s\n' "$1" "$2" "$3"
  fi
}
purge_dict smoke_dict
DICT_ITEMS="$BASE/dict/items?typeCode=smoke_dict"

call "未登录不能取字典数据"         401 40100 "$BASE/dict/data?codes=smoke_dict"
call "字典编码不合法"               400 40000 -X POST "$BASE/dict/types" -H "$ADMIN" -H "$JSON" -d '{"code":"Bad Code","name":"x"}'
call "字典名称不能为空"             400 40000 -X POST "$BASE/dict/types" -H "$ADMIN" -H "$JSON" -d '{"code":"smoke_dict","name":""}'
call "新增字典"                     200 0 -X POST "$BASE/dict/types" -H "$ADMIN" -H "$JSON" -d '{"code":"smoke_dict","name":"\u5192\u70df\u5b57\u5178","status":1,"remark":"smoke"}'   # 冒烟字典
call "字典编码不能重复"             400 40003 -X POST "$BASE/dict/types" -H "$ADMIN" -H "$JSON" -d '{"code":"smoke_dict","name":"again"}'
DICT_ID=$(curl -s -m 10 "$BASE/dict/types?keyword=smoke_dict" -H "$ADMIN" | sed -nE 's/.*"id":([0-9]+),"code":"smoke_dict".*/\1/p' | head -1)
if [ -z "$DICT_ID" ]; then
  FAIL=$((FAIL + 1))
  printf 'FAIL  新增字典\n      没有拿到新建字典的 ID\n'
fi

call "新增字典项(键值 a，排序 1)"   200 0 -X POST "$BASE/dict/items" -H "$ADMIN" -H "$JSON" -d '{"typeCode":"smoke_dict","label":"A","value":"a","tagType":"success","sort":1,"status":1}'
call "新增字典项(键值 c，排序 3)"   200 0 -X POST "$BASE/dict/items" -H "$ADMIN" -H "$JSON" -d '{"typeCode":"smoke_dict","label":"C","value":"c","tagType":"warning","sort":3,"status":1}'
call "新增字典项(不传状态和样式)"   200 0 -X POST "$BASE/dict/items" -H "$ADMIN" -H "$JSON" -d '{"typeCode":"smoke_dict","label":"B","value":"b","sort":2}'
call "同一个字典下键值不能重复"     400 40003 -X POST "$BASE/dict/items" -H "$ADMIN" -H "$JSON" -d '{"typeCode":"smoke_dict","label":"A2","value":"a"}'
call "字典项键值不能有空格"         400 40000 -X POST "$BASE/dict/items" -H "$ADMIN" -H "$JSON" -d '{"typeCode":"smoke_dict","label":"X","value":"a b"}'
call "字典项样式不合法"             400 40000 -X POST "$BASE/dict/items" -H "$ADMIN" -H "$JSON" -d '{"typeCode":"smoke_dict","label":"X","value":"x","tagType":"huge"}'
call "字典项显示名称不能为空"       400 40000 -X POST "$BASE/dict/items" -H "$ADMIN" -H "$JSON" -d '{"typeCode":"smoke_dict","label":"","value":"x"}'
call "不能给不存在的字典加字典项"   400 40000 -X POST "$BASE/dict/items" -H "$ADMIN" -H "$JSON" -d '{"typeCode":"no_such_dict","label":"X","value":"x"}'
call "字典项必须说明属于哪个字典"   400 40000 -X POST "$BASE/dict/items" -H "$ADMIN" -H "$JSON" -d '{"label":"X","value":"x"}'
# 字典项列表按排序值升序；不传状态时默认启用
expect_eq "字典项按排序值排列" '"value":"a" "value":"b" "value":"c" ' \
  "$(curl -s -m 10 "$DICT_ITEMS" -H "$ADMIN" | grep -oE '"value":"[a-z]+"' | tr '\n' ' ')"
expect_contains "字典类型列表带字典项数量" '"itemCount":3' "$BASE/dict/types?keyword=smoke_dict" -H "$ADMIN"
expect_not_contains "按状态筛选时不返回另一个状态的" '"code":"smoke_dict"' "$BASE/dict/types?status=0&keyword=smoke_dict" -H "$ADMIN"
# 页面取数据：只有启用的，一次可以取多个
expect_contains "按编码取字典数据" '"smoke_dict":{"list":[{"id":' "$BASE/dict/data?codes=smoke_dict" -H "$ADMIN"
expect_contains "内置的通用启停字典" '"sys_normal_disable":{"list":[{"id":' "$BASE/dict/data?codes=sys_normal_disable" -H "$ADMIN"
expect_not_contains "不认识的编码不在结果里" 'no_such_dict' "$BASE/dict/data?codes=smoke_dict,no_such_dict" -H "$ADMIN"
call "取字典数据要带编码"           400 40000 "$BASE/dict/data" -H "$ADMIN"
# 字典数据所有登录用户都能取，管理只有有权限码的人可以
expect_contains "演示账号能取字典数据" '"smoke_dict":{"list":[{"id":' "$BASE/dict/data?codes=smoke_dict" -H "$DEMO"
call "演示账号不能查看字典类型"     403 40300 "$BASE/dict/types" -H "$DEMO"
call "演示账号不能新增字典"         403 40300 -X POST "$BASE/dict/types" -H "$DEMO" -H "$JSON" -d '{"code":"smoke_dict2","name":"x"}'
call "演示账号不能新增字典项"       403 40300 -X POST "$BASE/dict/items" -H "$DEMO" -H "$JSON" -d '{"typeCode":"smoke_dict","label":"X","value":"x"}'
expect_not_contains "演示账号的菜单里没有字典管理页" '"name":"字典管理"' "$BASE/auth/profile" -H "$DEMO"
call "演示账号登出"                 200 0 -X POST "$BASE/auth/logout" -H "$DEMO"
expect_contains "超级管理员的菜单里有字典管理页" '"name":"字典管理"' "$BASE/auth/profile" -H "$ADMIN"

# 修改字典项：按字典编码和键值找到它的 ID
dict_item_id() {
  curl -s -m 10 "$DICT_ITEMS" -H "$ADMIN" |
    grep -oE "\"id\":[0-9]+,\"typeCode\":\"smoke_dict\",\"label\":\"[^\"]*\",\"value\":\"$1\"" | grep -oE '[0-9]+' | head -1
}
ITEM_A=$(dict_item_id a)
ITEM_B=$(dict_item_id b)
call "修改字典项"                   200 0 -X PUT "$BASE/dict/items/$ITEM_B" -H "$ADMIN" -H "$JSON" -d '{"label":"B2","value":"b","tagType":"danger","sort":2,"status":1}'
expect_contains "字典项修改后生效" '"label":"B2","value":"b","tagType":"danger"' "$DICT_ITEMS" -H "$ADMIN"
call "把键值改成已有的"             400 40003 -X PUT "$BASE/dict/items/$ITEM_B" -H "$ADMIN" -H "$JSON" -d '{"label":"B2","value":"a"}'
call "修改不存在的字典项"           404 40400 -X PUT "$BASE/dict/items/999999" -H "$ADMIN" -H "$JSON" -d '{"label":"x","value":"x"}'
call "停用一个字典项"               200 0 -X PUT "$BASE/dict/items/$ITEM_A" -H "$ADMIN" -H "$JSON" -d '{"label":"A","value":"a","tagType":"success","sort":1,"status":0}'
expect_contains "管理列表里停用的字典项还在" '"value":"a"' "$DICT_ITEMS" -H "$ADMIN"
expect_not_contains "取数据时不返回停用的字典项" '"value":"a"' "$BASE/dict/data?codes=smoke_dict" -H "$ADMIN"
call "字典不存在时字典项列表是 404" 404 40400 "$BASE/dict/items?typeCode=no_such_dict" -H "$ADMIN"
call "字典项列表要带字典编码"       400 40000 "$BASE/dict/items" -H "$ADMIN"

# 修改字典：编码不能改（入参里没有它），停用之后整个字典都不再返回
call "修改字典"                     200 0 -X PUT "$BASE/dict/types/$DICT_ID" -H "$ADMIN" -H "$JSON" -d '{"name":"smoke_dict","status":1,"remark":"changed"}'
expect_contains "字典修改后生效" '"code":"smoke_dict","name":"smoke_dict","status":1,"remark":"changed"' "$BASE/dict/types?keyword=smoke_dict" -H "$ADMIN"
call "修改不存在的字典"             404 40400 -X PUT "$BASE/dict/types/999999" -H "$ADMIN" -H "$JSON" -d '{"name":"x","status":1}'
call "有字典项时不能删除字典"       400 40004 -X DELETE "$BASE/dict/types/$DICT_ID" -H "$ADMIN"
call "停用整个字典"                 200 0 -X PUT "$BASE/dict/types/$DICT_ID" -H "$ADMIN" -H "$JSON" -d '{"name":"smoke_dict","status":0}'
expect_not_contains "停用的字典不返回数据" 'smoke_dict' "$BASE/dict/data?codes=smoke_dict" -H "$ADMIN"

# 清理：字典项删干净之后才能删字典
for item in $ITEM_A $ITEM_B $(dict_item_id c); do
  call "删除字典项"                 200 0 -X DELETE "$BASE/dict/items/$item" -H "$ADMIN"
done
call "删除不存在的字典项"           404 40400 -X DELETE "$BASE/dict/items/999999" -H "$ADMIN"
call "删除字典"                     200 0 -X DELETE "$BASE/dict/types/$DICT_ID" -H "$ADMIN"
call "删除不存在的字典"             404 40400 -X DELETE "$BASE/dict/types/999999" -H "$ADMIN"

# 字典的增删改也会记进操作日志（日志最多晚一秒多落库）
sleep 3
expect_contains "字典操作被记进操作日志" '"module":"dict","name":"新增字典"' "$LOGS" -H "$ADMIN"

echo "-- 会话管理"
call "禁用用户"                     200 0 -X PUT "$BASE/users/$USER_ID/status" -H "$ADMIN" -H "$JSON" -d '{"status":0}'
call "被禁用的用户 token 立即失效"   401 40100 "$BASE/users" -H "$USER"
# 上面在"个人中心"里把 smoke_user 的密码改成了 Smoke@2027
call "被禁用的用户不能登录"          400 40002 -X POST "$BASE/auth/login" -H "$JSON" -d '{"username":"smoke_user","password":"Smoke@2027"}'
call "重新启用用户"                 200 0 -X PUT "$BASE/users/$USER_ID/status" -H "$ADMIN" -H "$JSON" -d '{"status":1}'
USER_TOKEN=$(login smoke_user 'Smoke@2027')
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
