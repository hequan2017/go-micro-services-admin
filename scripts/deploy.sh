#!/usr/bin/env bash
# go-micro-services-admin 部署脚本，在服务器上的仓库根目录执行：
#
#   bash scripts/deploy.sh                   构建、启动（或更新）全部服务，等就绪，跑冒烟测试
#   SMOKE=0 bash scripts/deploy.sh           跳过冒烟测试
#   bash scripts/deploy.sh web admin-api     只更新这几个服务（名字同 deploy/docker-compose.yml）
#   ADMIN_PASS=xxx bash scripts/deploy.sh    管理员密码不是默认值时，冒烟测试用它登录
#
# 第一次部署之前先把 deploy/.env 准备好（照 deploy/.env.example 填），Nacos 的管理员密码要先初始化，
# 都见 README 的"部署"。需要 bash、Docker（带 compose 插件）和 curl。
#
# 已有部署升级到新版本：git pull 之后直接再跑一次。库里的数据不会被动，表结构由服务启动时增量迁移。

set -euo pipefail

cd "$(dirname "$0")/.."
cd deploy

fail() {
  echo
  echo "部署失败：$*" >&2
  # 出错时把现状贴出来，不用再手动去翻
  docker compose --profile app ps --all --format 'table {{.Name}}\t{{.Status}}' 2>/dev/null | head -12 >&2 || true
  exit 1
}

# env_value 读出 .env 里某个变量的值：去掉两侧成对的引号，不打印别的
env_value() {
  sed -nE "s/^$1=['\"]?([^'\"]*)['\"]?[[:space:]]*$/\1/p" .env | tail -1
}

# ---- 先检查 .env：缺了哪一项，起来之后容器只会没完没了地重启，不如在这里说清楚 ----
[ -f .env ] || fail "没有 deploy/.env。先 cp .env.example .env，再按里面的注释填好。"
secret=$(env_value ADMIN_JWT_SECRET)
[ -n "$secret" ] || fail "deploy/.env 里的 ADMIN_JWT_SECRET 是空的。用 openssl rand -hex 32 生成一个填进去；留空的话 admin-api 拒绝启动。"
[ "${#secret}" -ge 32 ] || fail "ADMIN_JWT_SECRET 太短（${#secret} 个字符），至少要 32 个。"
[ -n "$(env_value NACOS_ADMIN_PASSWORD)" ] || fail "deploy/.env 里的 NACOS_ADMIN_PASSWORD 是空的：后端靠它连接 Nacos。"
API_PORT=$(env_value API_PORT)
API_PORT=${API_PORT:-8888}
WEB_PORT=$(env_value WEB_PORT)
WEB_PORT=${WEB_PORT:-80}

# 应用服务挂在 app 这个 profile 下，带上它才会参与
compose() { docker compose --profile app "$@"; }

# 要更新的服务；没传就是全部
targets=("$@")

echo "==> 拉取配套服务的镜像"
# 拉不到就停在这里，运行中的容器不受影响
compose pull --quiet mysql redis nacos

echo "==> 构建镜像"
compose build "${targets[@]}"

echo "==> 启动 / 更新"
if [ "${#targets[@]}" -gt 0 ]; then
  # 只动点名的那几个，不牵连它们依赖的服务
  compose up -d --no-deps "${targets[@]}"
else
  compose up -d
fi

echo "==> 等 admin-api 就绪（最多 90 秒）"
ready_url="http://127.0.0.1:${API_PORT}/readyz"
ready=0
for _ in $(seq 1 90); do
  if curl -sf -m 3 "$ready_url" >/dev/null 2>&1; then
    ready=1
    break
  fi
  sleep 1
done
[ "$ready" = 1 ] || {
  compose logs --no-color --tail=30 nacos admin-api system-rpc example-rpc 2>&1 | tail -70 >&2 || true
  fail "admin-api 在 90 秒内没有就绪（$ready_url 一直是非 200）。上面是最近的日志。"
}

if [ "${SMOKE:-1}" = 1 ]; then
  echo "==> 冒烟测试"
  cd ..
  if ! BASE="http://127.0.0.1:${API_PORT}/api/v1" bash scripts/smoke.sh; then
    fail "冒烟测试有没有通过的用例，或者没能登录（管理员密码不是默认值时用 ADMIN_USER=... ADMIN_PASS=... 指定）。
服务本身已经起来了，修好之后可以单独再跑：bash scripts/smoke.sh"
  fi
fi

echo
echo "部署完成：前端 http://<本机地址>:${WEB_PORT}/ ，接口（仅本机）http://127.0.0.1:${API_PORT}/api/v1"
