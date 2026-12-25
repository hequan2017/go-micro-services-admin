#!/usr/bin/env bash
# 在 GitHub Actions 里跑一条检查命令：成功时原样输出；失败时除了原样输出，
# 还把输出里出错的部分作为注解贴到运行页面上，不用打开日志就能看到是哪条检查、哪个测试失败了。
#
#   bash scripts/ci-run.sh <标题> <命令...>
#
# 注解必须写成单行，一条最多 4KB，一步最多 10 条错误注解。所以只保留从第一条测试失败或编译错误
# 开始的部分（都没有就保留最后 80 行），按行切成每条不超过约 3.5KB，一共最多 10 条；
# 单行超过 800 个字符的截短。换行写成 %0A，回车写成 %0D，百分号写成 %25。
# 本地也能直接用：没有 Actions 的时候注解只会打印在输出里。

set -u

title="$1"
shift

log=$(mktemp)
trap 'rm -f "$log"' EXIT
"$@" > "$log" 2>&1
rc=$?
cat "$log"
[ "$rc" -eq 0 ] && exit 0

label="$title，退出码 $rc"
# 第一条真正出错的位置：某个测试失败、panic、编译错误，或者 go-zero 的 fatal 日志。
# 结尾的 FAIL 汇总行不算，它后面什么都没有；一条标记都没有时保留最后 80 行
first=$(grep -nE -m1 '^--- FAIL|^panic:|^[^ :]+\.go:[0-9]+:|"level":"(error|fatal)"' "$log" | cut -d: -f1)
if [ -z "$first" ]; then
  total=$(wc -l < "$log")
  first=$(( total > 80 ? total - 79 : 1 ))
fi

# 接下来逐行处理。先在 UTF-8 下按字符截短，再切回 LC_ALL=C 按字节算长度，不受环境 locale 的影响
count=0
chunk=''
emit() {
  count=$((count + 1))
  if [ "$count" -le 10 ]; then
    printf '::error title=%s::%s\n' "$label" "$1"
  elif [ "$count" -eq 11 ]; then
    printf '::warning title=%s::还有更多输出没有贴出来，完整内容见日志\n' "$label"
  fi
}

while IFS= read -r line || [ -n "$line" ]; do
  # 单行太长（比如带调用栈的 JSON 日志）就截到 800 个字符。一个字符最多 4 字节，
  # 截完不超过 3200 字节，放得进一条注解，也不会把一个字切成两半
  LC_ALL=C.UTF-8
  if [ "${#line}" -gt 800 ]; then
    line="${line:0:800} [...]"
  fi
  LC_ALL=C
  line=${line//%/%25}
  line=${line//$'\r'/%0D}
  if [ -n "$chunk" ] && [ $(( ${#chunk} + ${#line} + 4 )) -gt 3800 ]; then
    emit "${chunk%'%0A'}"
    chunk=''
  fi
  chunk+="${line}%0A"
done < <(tail -n +"$first" "$log")
[ -n "$chunk" ] && emit "${chunk%'%0A'}"
exit "$rc"
