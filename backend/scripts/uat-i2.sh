#!/usr/bin/env bash
# I-2 UAT：3 个鲜果批 → 2 个池，覆盖一池多批、一批多池与占比追溯。
# 依赖演示基础数据：物料 9=青梅鲜果、仓库 4；可用 BASE/DB/USER/PASS 覆盖。
set -euo pipefail
BASE="${BASE:-http://127.0.0.1:18090/api}"
DB="${QM_ERP_DB_DSN:-/tmp/qm_verify2.db}"
USERNAME="${QM_ERP_USER:-admin}"
PASSWORD="${QM_ERP_PASS:-admin123}"
SUF="$(date +%H%M%S)"
TODAY="$(date +%F)"
pool() { printf '%s' "$1" | jq -r "$2"; }
api() {
  local method="$1" path="$2" body="${3:-}"
  if [ -n "$body" ]; then
    curl -sS -X "$method" "$BASE$path" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d "$body"
  else
    curl -sS -X "$method" "$BASE$path" -H "Authorization: Bearer $TOKEN"
  fi
}
need_ok() { [ "$(printf '%s' "$1" | jq -r .code)" = "200" ] || { echo "FAIL: $2 -> $1" >&2; exit 1; }; }
[ -f "$DB" ] || { echo "缺少数据库 $DB" >&2; exit 1; }
TOKEN="$(curl -sS -X POST "$BASE/auth/login" -H 'Content-Type: application/json' -d "{\"username\":\"$USERNAME\",\"password\":\"$PASSWORD\"}" | jq -r .data.token)"
[ -n "$TOKEN" ] && [ "$TOKEN" != "null" ] || { echo "登录失败" >&2; exit 1; }

# 3 个鲜果批次（演示物料 9、仓库 4），直接落库存批次以便快速 UAT。
for i in 1 2 3; do
  sqlite3 "$DB" "INSERT INTO inventory_batches (created_at,updated_at,batch_no,material_id,warehouse_id,qty,allocated_qty,available_qty,production_date,expiry_date,earliest_ship_date,qc_status,stock_status,source_type,source_id,source_no,is_history,in_date,grade,remark) VALUES (datetime('now','localtime'),datetime('now','localtime'),'UAT${SUF}0${i}',9,4,100,0,100,date('now','localtime','-1 day')||' 00:00:00',date('now','localtime','+30 day')||' 00:00:00',date('now','localtime','-1 day')||' 00:00:00','合格','正常','uat',0,'',0,date('now','localtime')||' 00:00:00','','I2 UAT 鲜果');"
done
BATCHES=($(sqlite3 "$DB" "SELECT id FROM inventory_batches WHERE batch_no LIKE 'UAT${SUF}%' ORDER BY id;"))
[ "${#BATCHES[@]}" -eq 3 ] || { echo "鲜果批创建失败" >&2; exit 1; }

mkpool() {
  local code="$1" loc="$2"
  local r
  r="$(api POST /pools "{\"code\":\"$code\",\"zone\":\"Z\",\"location_code\":\"$loc\",\"container_type\":\"水泥池\",\"workshop\":\"一车间\",\"capacity_kg\":5000,\"status\":\"空闲\"}")"
  need_ok "$r" "创建池 $code"
  pool "$r" .data.id
}
P1="$(mkpool "UAT${SUF}A" "91")"
P2="$(mkpool "UAT${SUF}B" "92")"
IN_AT="$TODAY"
r1="$(api POST /pool-batches "{\"pool_id\":$P1,\"fresh_batch_ids\":[${BATCHES[0]},${BATCHES[1]},${BATCHES[2]}],\"qtys\":[40,30,30],\"salt_qty\":20,\"salt_ratio\":20,\"lime_qty\":2,\"in_at\":\"$IN_AT\"}")"
need_ok "$r1" "池1 一池多批入池"
PB1="$(pool "$r1" .data.id)"
r2="$(api POST /pool-batches "{\"pool_id\":$P2,\"fresh_batch_ids\":[${BATCHES[2]}],\"qtys\":[10],\"salt_qty\":2,\"salt_ratio\":20,\"lime_qty\":0.5,\"in_at\":\"$IN_AT\"}")"
need_ok "$r2" "池2 一批多池入池"
PB2="$(pool "$r2" .data.id)"
d1="$(api GET "/pool-batches/$PB1")"
d2="$(api GET "/pool-batches/$PB2")"
need_ok "$d1" "池1 详情"; need_ok "$d2" "池2 详情"
[ "$(printf '%s' "$d1" | jq '.data.sources|length')" -eq 3 ] || { echo "池1 来源数不是 3" >&2; exit 1; }
[ "$(printf '%s' "$d1" | jq '[.data.sources[].ratio]|add|round')" -eq 1 ] || { echo "池1 占比合计不为 100%" >&2; exit 1; }
[ "$(printf '%s' "$d2" | jq '.data.sources|length')" -eq 1 ] || { echo "池2 来源数不是 1" >&2; exit 1; }

# 每个池各 3 次作业 → 池检 → 出池 → 梅坯批 → 反查出池追溯。
for pair in "$PB1:100" "$PB2:10"; do
  PB="${pair%%:*}"; QTY="${pair##*:}"
  for t in 翻池 补盐 巡池; do
    OPBODY="$(jq -cn --arg t "$t" '{type:$t,salt_degree:21,ph:3.6}')"
    need_ok "$(api POST "/pool-batches/$PB/operations" "$OPBODY")" "池 $PB 作业 $t"
  done
  INS="$(api POST "/pool-batches/$PB/inspections")"
  need_ok "$INS" "池 $PB 发起检验"
  IID="$(printf '%s' "$INS" | jq -r .data.id)"
  ITEM="$(api GET "/qc-inspections/$IID" | jq -r '.data.values[0].item_id')"
  VALBODY="$(jq -cn --argjson iid "$ITEM" '{values:[{item_id:$iid,measured_value:"21"}]}')"
  api PUT "/qc-inspections/$IID" "$VALBODY" >/dev/null
  need_ok "$(api PUT "/qc-inspections/$IID/complete")" "池 $PB 检验判定"
  need_ok "$(api PUT "/qc-inspections/$IID/approve" '{"concession":false}')" "池 $PB 检验复核"
  OUTBODY="$(jq -cn --argjson q "$QTY" '{qty:$q,destination:"直接包装",warehouse_id:4,material_id:10}')"
  need_ok "$(api POST "/pool-batches/$PB/outbound" "$OUTBODY")" "池 $PB 出池转梅坯"
  SERIAL="$(sqlite3 "$DB" "SELECT serial_no FROM pool_batches WHERE id=$PB;")"
  N="$(sqlite3 "$DB" "SELECT count(*) FROM inventory_batches WHERE source_id=$PB AND source_type='出池转梅坯';")"
  R="$(sqlite3 "$DB" "SELECT count(*) FROM batch_relations WHERE parent_batch_no='$SERIAL' AND relation_type='出池' AND ratio=1;")"
  [ "$N" -eq 1 ] && [ "$R" -ge 1 ] || { echo "池 $PB 出池批次/追溯缺失：batch=$N relation=$R" >&2; exit 1; }
done

echo "UAT-I2 PASS：3 鲜果批 → 2 池，池1 一池多批 3 来源占比 100%，池2 一批多池来源 1 条（池批 ${PB1}/${PB2}）"
