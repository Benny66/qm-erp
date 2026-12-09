#!/usr/bin/env bash
# 审批闭环冒烟：价格审核 → 质检验收 → 大额净重审核 → 结算审核/付款。
# 临时 db + 随机端口，不碰开发库；失败即退出并打印最后一次响应。
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BACKEND_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
TMP_DIR="$(mktemp -d /tmp/qm_smoke_approvals_XXXXXX)"
DB_FILE="$TMP_DIR/smoke.db"
BIN_FILE="$TMP_DIR/server"
SERVER_LOG="$TMP_DIR/server.log"
PORT="$((20000 + RANDOM % 20000))"
BASE_URL="http://127.0.0.1:${PORT}"
SERVER_PID=""
TOKEN=""
TODAY="$(date +%F)"
RUN_ID="$(date +%s)"

cleanup() {
  [[ -n "$SERVER_PID" ]] && kill "$SERVER_PID" 2>/dev/null || true
  [[ -n "$SERVER_PID" ]] && wait "$SERVER_PID" 2>/dev/null || true
  rm -rf "$TMP_DIR"
}
trap cleanup EXIT

api() {
  local method="$1" path="$2" body="${3:-}"
  if [[ -n "$body" ]]; then
    curl -sS -X "$method" "$BASE_URL/api$path" \
      -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d "$body"
  else
    curl -sS -X "$method" "$BASE_URL/api$path" -H "Authorization: Bearer $TOKEN"
  fi
}

fail() {
  echo "❌ $1" >&2
  echo "响应: $2" >&2
  exit 1
}

echo "==> 构建后端..."
(cd "$BACKEND_DIR" && go build -o "$BIN_FILE" .)

echo "==> 启动服务（端口 ${PORT}，临时 db）..."
QM_ERP_SERVER_PORT="$PORT" QM_ERP_DB_DSN="$DB_FILE" QM_ERP_GIN_MODE=release \
  "$BIN_FILE" >"$SERVER_LOG" 2>&1 &
SERVER_PID=$!
for _ in $(seq 1 40); do
  curl -sf "$BASE_URL/api/system/info" >/dev/null 2>&1 && break
  sleep 0.5
done

LOGIN="$(curl -sf -X POST "$BASE_URL/api/auth/login" -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"admin123"}')"
TOKEN="$(echo "$LOGIN" | jq -r '.data.token // empty')"
[[ -n "$TOKEN" ]] || fail "登录失败" "$LOGIN"

echo "==> 建主数据..."
MAT="$(api POST /materials '{"name":"冒烟青梅","category":"鲜果","variety":"青竹梅","base_unit":"kg","status":1}')"
MID="$(echo "$MAT" | jq -r '.data.id // empty')"
SUP="$(api POST /suppliers '{"name":"冒烟农户","type":"农户","origin":"普宁","settle_type":"现款","assessment_status":"合格","contact":"冒烟","phone":"13800000000","address":"普宁","status":1}')"
SID="$(echo "$SUP" | jq -r '.data.id // empty')"
WH="$(api POST /warehouses '{"code":"WHSMOKE","name":"冒烟原料库","type":"原料库","status":1}')"
WID="$(echo "$WH" | jq -r '.data.id // empty')"
[[ -n "$MID" && -n "$SID" && -n "$WID" ]] || fail "主数据创建失败" "$MAT $SUP $WH"

echo "==> 价格审核..."
PRICE="$(api POST /purchase-prices "{\"effective_date\":\"${TODAY}T00:00:00+08:00\",\"items\":[{\"variety\":\"青竹梅\",\"grade\":\"一级\",\"unit_price\":5,\"deviation_threshold\":10}]}")"
PID="$(echo "$PRICE" | jq -r '.data.id // empty')"
[[ -n "$PID" ]] || fail "建价格表失败" "$PRICE"
api PUT "/purchase-prices/$PID/submit" >/dev/null
APPROVE="$(api PUT "/purchase-prices/$PID/approve")"
[[ "$(echo "$APPROVE" | jq -r '.code')" == "200" ]] || fail "价格审核失败" "$APPROVE"

echo "==> 普通收购验收..."
R1="$(api POST /purchase-receipts "{\"client_uuid\":\"smoke-${RUN_ID}-1\",\"point\":\"冒烟磅点\",\"supplier_id\":$SID,\"material_id\":$MID,\"variety\":\"青竹梅\",\"grade\":\"一级\",\"gross_weight\":102,\"tare_weight\":2,\"settle_type\":\"现款\"}")"
R1_ID="$(echo "$R1" | jq -r '.data.id // empty')"
[[ -n "$R1_ID" ]] || fail "普通开单失败" "$R1"
INSPECT="$(api PUT "/purchase-receipts/$R1_ID/inspect" "{\"conclusion\":\"合格\",\"warehouse_id\":$WID}")"
[[ "$(echo "$INSPECT" | jq -r '.code')" == "200" ]] || fail "验收失败" "$INSPECT"

echo "==> 大额审核门禁..."
R2="$(api POST /purchase-receipts "{\"client_uuid\":\"smoke-${RUN_ID}-2\",\"point\":\"冒烟磅点\",\"supplier_id\":$SID,\"material_id\":$MID,\"variety\":\"青竹梅\",\"grade\":\"一级\",\"gross_weight\":6002,\"tare_weight\":2,\"settle_type\":\"现款\"}")"
R2_ID="$(echo "$R2" | jq -r '.data.id // empty')"
[[ "$(echo "$R2" | jq -r '.data.large_weight_pending')" == "true" ]] || fail "大额单未进入待审" "$R2"
BLOCK="$(api PUT "/purchase-receipts/$R2_ID/inspect" "{\"conclusion\":\"合格\",\"warehouse_id\":$WID}")"
[[ "$(echo "$BLOCK" | jq -r '.code')" == "400" ]] || fail "大额待审应禁止验收" "$BLOCK"
APPROVE_W="$(api PUT "/purchase-receipts/$R2_ID/approve-weight" '{"reason":"冒烟复核"}')"
[[ "$(echo "$APPROVE_W" | jq -r '.code')" == "200" ]] || fail "大额审核失败" "$APPROVE_W"

echo "==> 结算审核后再付款..."
SET="$(api POST /settlements "{\"supplier_id\":$SID,\"receipt_ids\":[$R1_ID],\"pay_method\":\"现金\"}")"
SET_ID="$(echo "$SET" | jq -r '.data.id // empty')"
[[ -n "$SET_ID" ]] || fail "建结算失败" "$SET"
[[ "$(echo "$SET" | jq -r '.data.audit_status')" == "待审核" ]] || fail "新结算应待审核" "$SET"
PAY_EARLY="$(api PUT "/settlements/$SET_ID/payments" '{"amount":10,"method":"现金"}')"
[[ "$(echo "$PAY_EARLY" | jq -r '.code')" == "400" ]] || fail "未审核不得付款" "$PAY_EARLY"
AUDIT="$(api PUT "/settlements/$SET_ID/audit" '{"reason":"冒烟审核"}')"
[[ "$(echo "$AUDIT" | jq -r '.code')" == "200" ]] || fail "结算审核失败" "$AUDIT"
PAY="$(api PUT "/settlements/$SET_ID/payments" '{"amount":10,"method":"现金"}')"
[[ "$(echo "$PAY" | jq -r '.code')" == "200" ]] || fail "审核后付款失败" "$PAY"

echo "==> 权限与附件归属..."
ROLES="$(api GET /roles/all)"
SALES_ROLE_ID="$(echo "$ROLES" | jq -r '.data[] | select(.code=="sales") | .id' | head -1)"
[[ -n "$SALES_ROLE_ID" ]] || fail "未找到 sales 角色" "$ROLES"
LOW_USER="$(api POST /users "{\"username\":\"smoke_low_${RUN_ID}\",\"password\":\"smoke123\",\"real_name\":\"低权冒烟\",\"role_ids\":[$SALES_ROLE_ID]}")"
[[ "$(echo "$LOW_USER" | jq -r '.code')" == "200" ]] || fail "创建低权用户失败" "$LOW_USER"
LOW_LOGIN="$(curl -sS -X POST "$BASE_URL/api/auth/login" -H 'Content-Type: application/json' -d "{\"username\":\"smoke_low_${RUN_ID}\",\"password\":\"smoke123\"}")"
LOW_TOKEN="$(echo "$LOW_LOGIN" | jq -r '.data.token // empty')"
[[ -n "$LOW_TOKEN" ]] || fail "低权用户登录失败" "$LOW_LOGIN"
DENY="$(curl -sS -X PUT "$BASE_URL/api/settlements/$SET_ID/audit" -H "Authorization: Bearer $LOW_TOKEN" -H 'Content-Type: application/json' -d '{"reason":"越权"}')"
[[ "$(echo "$DENY" | jq -r '.code')" == "403" ]] || fail "无权限应返回业务码 403" "$DENY"
sleep 0.3
DENY_LOG="$(api GET "/logs/operation?page=1&page_size=10&keyword=/settlements/$SET_ID/audit")"
[[ "$(echo "$DENY_LOG" | jq '[.data.list[] | select(.status==0)] | length')" -ge 1 ]] || fail "越权请求在操作日志中应标记失败" "$DENY_LOG"

ATTACH_DENY="$(curl -sS "$BASE_URL/api/attachments?owner_type=supplier&owner_id=1" -H "Authorization: Bearer $LOW_TOKEN")"
[[ "$(echo "$ATTACH_DENY" | jq -r '.code')" == "403" ]] || fail "无 suppliers:view 不得查看供应商附件" "$ATTACH_DENY"

printf 'attachment-smoke' >"$TMP_DIR/voucher.png"
BAD_OWNER="$(curl -sS -X POST "$BASE_URL/api/attachments" -H "Authorization: Bearer $TOKEN" -F "file=@$TMP_DIR/voucher.png" -F owner_type=supplier -F owner_id=999999)"
[[ "$(echo "$BAD_OWNER" | jq -r '.code')" == "400" ]] || fail "非法 owner_id 应拒绝" "$BAD_OWNER"
[[ "$(echo "$BAD_OWNER" | jq -r '.message')" == "附件归属对象不存在" ]] || fail "非法 owner_id 提示不符" "$BAD_OWNER"

echo "==> 驾驶舱与日志保留..."
COCKPIT="$(api GET /dashboard/cockpit)"
[[ "$(echo "$COCKPIT" | jq -r '.code')" == "200" ]] || fail "驾驶舱接口失败" "$COCKPIT"
[[ "$(echo "$COCKPIT" | jq -r '.data.today_count')" -ge 1 ]] || fail "驾驶舱今日单数应 >=1" "$COCKPIT"
[[ "$(echo "$COCKPIT" | jq -r '.data.inventory | type')" == "array" ]] || fail "驾驶舱库存应为数组" "$COCKPIT"

OLD_LOG_HTTP="$(curl -sS -o "$TMP_DIR/old-log.json" -w '%{http_code}' -X DELETE "$BASE_URL/api/logs/operation" -H "Authorization: Bearer $TOKEN")"
[[ "$OLD_LOG_HTTP" == "404" ]] || fail "日志清空接口应 404，实际 $OLD_LOG_HTTP" "$(cat "$TMP_DIR/old-log.json")"

echo "✅ 审批闭环冒烟通过：价格审核 / 质检验收 / 大额审核 / 结算审核付款 / 越权拒绝 / 附件归属 / 驾驶舱 / 日志保留"
