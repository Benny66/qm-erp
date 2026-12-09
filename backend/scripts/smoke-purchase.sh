#!/usr/bin/env bash
# 收购链路冒烟：登录 → 主数据 → 价格表 → 开单 → 验收 → 批次 → 盘点 → 导出。
# 用临时 db + 随机端口，不碰开发库；每一步失败即退出并打印响应。
set -euo pipefail

if ! command -v jq >/dev/null 2>&1; then
  echo "❌ 需要 jq 解析响应（macOS: brew install jq）" >&2
  exit 1
fi

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BACKEND_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
TMP_DIR="$(mktemp -d /tmp/qm_purchase_smoke_XXXXXX)"
DB_FILE="$TMP_DIR/purchase.db"
BIN_FILE="$TMP_DIR/server"
SERVER_LOG="$TMP_DIR/server.log"
PORT="$((20000 + RANDOM % 20000))"
BASE_URL="http://127.0.0.1:${PORT}"
SERVER_PID=""
TOKEN=""
TODAY="$(date +%F)"

cleanup() {
  if [[ -n "$SERVER_PID" ]]; then
    kill "$SERVER_PID" 2>/dev/null || true
    wait "$SERVER_PID" 2>/dev/null || true
  fi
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

for _ in $(seq 1 30); do
  if curl -sf "$BASE_URL/api/system/info" >/dev/null 2>&1; then break; fi
  sleep 0.5
done

echo "==> 登录 admin..."
LOGIN="$(curl -sf -X POST "$BASE_URL/api/auth/login" -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"admin123"}')"
TOKEN="$(echo "$LOGIN" | jq -r '.data.token // empty')"
[[ -n "$TOKEN" ]] || fail "登录失败" "$LOGIN"

echo "==> 建物料 / 供应商 / 仓库..."
MAT="$(api POST /materials '{"name":"烟雾鲜果","category":"鲜果","variety":"青竹梅","base_unit":"kg","status":1}')"
MID="$(echo "$MAT" | jq -r '.data.id // empty')"
[[ -n "$MID" ]] || fail "建物料失败" "$MAT"

SUP="$(api POST /suppliers '{"name":"烟雾农户","type":"农户","origin":"普宁","settle_type":"现款","assessment_status":"合格","contact":"测试","phone":"13800000000","address":"普宁高埔","status":1}')"
SID="$(echo "$SUP" | jq -r '.data.id // empty')"
[[ -n "$SID" ]] || fail "建供应商失败" "$SUP"

WH="$(api POST /warehouses '{"code":"WH99","name":"烟雾原料库","type":"原料库","status":1}')"
WID="$(echo "$WH" | jq -r '.data.id // empty')"
[[ -n "$WID" ]] || fail "建仓库失败" "$WH"

echo "==> 建价格表并发布..."
PRICE="$(api POST /purchase-prices "{\"effective_date\":\"${TODAY}T00:00:00+08:00\",\"items\":[{\"variety\":\"青竹梅\",\"grade\":\"一级\",\"unit_price\":5,\"deviation_threshold\":10}]}")"
PID="$(echo "$PRICE" | jq -r '.data.id // empty')"
[[ -n "$PID" ]] || fail "建价格表失败" "$PRICE"
api PUT "/purchase-prices/$PID/submit" >/dev/null
APPROVE="$(api PUT "/purchase-prices/$PID/approve")"
[[ "$(echo "$APPROVE" | jq -r '.code')" == "200" ]] || fail "价格审批失败" "$APPROVE"

echo "==> 开单（毛重 102 - 皮重 2 = 100kg）..."
RECEIPT="$(api POST /purchase-receipts "{\"client_uuid\":\"smoke-$RANDOM\",\"point\":\"高埔磅点\",\"supplier_id\":$SID,\"material_id\":$MID,\"variety\":\"青竹梅\",\"grade\":\"一级\",\"gross_weight\":102,\"tare_weight\":2,\"settle_type\":\"现款\"}")"
RID="$(echo "$RECEIPT" | jq -r '.data.id // empty')"
NET="$(echo "$RECEIPT" | jq -r '.data.net_weight')"
AMOUNT="$(echo "$RECEIPT" | jq -r '.data.amount')"
[[ -n "$RID" ]] || fail "开单失败" "$RECEIPT"
[[ "$NET" == "100" ]] || fail "净重应为 100，实际 $NET" "$RECEIPT"
[[ "$AMOUNT" == "500" ]] || fail "金额应为 500，实际 $AMOUNT" "$RECEIPT"

echo "==> 验收合格并生成批次..."
INSPECT="$(api PUT "/purchase-receipts/$RID/inspect" "{\"conclusion\":\"合格\",\"warehouse_id\":$WID}")"
BATCH_NO="$(echo "$INSPECT" | jq -r '.data.batch_no // empty')"
[[ -n "$BATCH_NO" ]] || fail "验收未生成批次" "$INSPECT"

echo "==> 批次查询..."
BATCHES="$(api GET "/inventory/batches?keyword=$BATCH_NO")"
[[ "$(echo "$BATCHES" | jq -r '.data.total')" == "1" ]] || fail "批次台账查不到 $BATCH_NO" "$BATCHES"

echo "==> 建盘点单（快照应有 1 行）..."
CHECK="$(api POST /inventory/checks "{\"warehouse_id\":$WID,\"remark\":\"冒烟盘点\"}")"
CID="$(echo "$CHECK" | jq -r '.data.id // empty')"
[[ -n "$CID" ]] || fail "建盘点单失败" "$CHECK"
DETAIL="$(api GET "/inventory/checks/$CID")"
[[ "$(echo "$DETAIL" | jq -r '.data.items | length')" == "1" ]] || fail "盘点明细应为 1 行" "$DETAIL"

echo "==> 进货查验导出..."
HTTP_CODE="$(curl -s -o "$TMP_DIR/inspection.xlsx" -w '%{http_code}' \
  -H "Authorization: Bearer $TOKEN" \
  "$BASE_URL/api/purchase-receipts/export/inspection?start=$TODAY&end=$TODAY")"
[[ "$HTTP_CODE" == "200" ]] || fail "导出失败 HTTP $HTTP_CODE" ""
[[ -s "$TMP_DIR/inspection.xlsx" ]] || fail "导出文件为空" ""

echo "✅ 收购冒烟通过：开单净重 100kg/金额 500 元 → 验收批次 $BATCH_NO → 盘点快照 → 查验导出"
