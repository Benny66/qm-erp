#!/usr/bin/env bash
# I-2 冒烟：入池→质检→出池→工单→领料→报工→过程检验→入库→不合格冻结/降级放行。
# 依赖演示主数据：物料 9/10/11、仓库 4、配方 1、检验项目 1、方案 2、工序模板 4。
set -euo pipefail
BASE="${BASE:-http://127.0.0.1:18090/api}"
DB="${QM_ERP_DB_DSN:-/tmp/qm_verify2.db}"
USERNAME="${QM_ERP_USER:-admin}"
PASSWORD="${QM_ERP_PASS:-admin123}"
SUF="$(date +%H%M%S)"
TODAY="$(date +%F)"
api() {
  local method="$1" path="$2" body="${3:-}"
  if [ -n "$body" ]; then
    curl -sS -X "$method" "$BASE$path" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d "$body"
  else
    curl -sS -X "$method" "$BASE$path" -H "Authorization: Bearer $TOKEN"
  fi
}
need_ok() { [ "$(printf '%s' "$1" | jq -r .code)" = "200" ] || { echo "FAIL: $2 -> $1" >&2; exit 1; }; }
getv() { printf '%s' "$1" | jq -r "$2"; }
[ -f "$DB" ] || { echo "缺少数据库 $DB" >&2; exit 1; }
TOKEN="$(curl -sS -X POST "$BASE/auth/login" -H 'Content-Type: application/json' -d "{\"username\":\"$USERNAME\",\"password\":\"$PASSWORD\"}" | jq -r .data.token)"
[ -n "$TOKEN" ] && [ "$TOKEN" != "null" ] || { echo "登录失败" >&2; exit 1; }

# 1. 鲜果与食盐库存（演示主数据）
sqlite3 "$DB" "INSERT INTO inventory_batches (created_at,updated_at,batch_no,material_id,warehouse_id,qty,allocated_qty,available_qty,production_date,expiry_date,earliest_ship_date,qc_status,stock_status,source_type,source_id,source_no,is_history,in_date,grade,remark) VALUES (datetime('now','localtime'),datetime('now','localtime'),'SMKF${SUF}',9,4,100,0,100,date('now','localtime','-1 day')||' 00:00:00',date('now','localtime','+30 day')||' 00:00:00',date('now','localtime','-1 day')||' 00:00:00','合格','正常','smoke',0,'',0,date('now','localtime')||' 00:00:00','','I2 冒烟鲜果');"
sqlite3 "$DB" "INSERT INTO inventory_batches (created_at,updated_at,batch_no,material_id,warehouse_id,qty,allocated_qty,available_qty,production_date,expiry_date,earliest_ship_date,qc_status,stock_status,source_type,source_id,source_no,is_history,in_date,grade,remark) VALUES (datetime('now','localtime'),datetime('now','localtime'),'SMKS${SUF}',11,4,100,0,100,date('now','localtime','-1 day')||' 00:00:00',date('now','localtime','+365 day')||' 00:00:00',date('now','localtime','-1 day')||' 00:00:00','合格','正常','smoke',0,'',0,date('now','localtime')||' 00:00:00','','I2 冒烟食盐');"
FRESH="$(sqlite3 "$DB" "SELECT id FROM inventory_batches WHERE batch_no='SMKF${SUF}';")"
[ -n "$FRESH" ] || { echo "鲜果批创建失败" >&2; exit 1; }

# 2. 新池 → 入池 → 池检 → 出池转梅坯
POOL="$(api POST /pools "{\"code\":\"SMK${SUF}\",\"zone\":\"Z\",\"location_code\":\"93\",\"container_type\":\"水泥池\",\"workshop\":\"一车间\",\"capacity_kg\":5000,\"status\":\"空闲\"}")"
need_ok "$POOL" "创建冒烟池"
PID="$(getv "$POOL" .data.id)"
PB="$(api POST /pool-batches "{\"pool_id\":$PID,\"fresh_batch_ids\":[$FRESH],\"qtys\":[100],\"salt_qty\":20,\"salt_ratio\":20,\"lime_qty\":2,\"in_at\":\"$TODAY\"}")"
need_ok "$PB" "入池"
PBID="$(getv "$PB" .data.id)"
INS="$(api POST "/pool-batches/$PBID/inspections")"
need_ok "$INS" "池批发起检验"
INSID="$(getv "$INS" .data.id)"
ITEM="$(api GET "/qc-inspections/$INSID" | jq -r '.data.values[0].item_id')"
api PUT "/qc-inspections/$INSID" "{\"values\":[{\"item_id\":$ITEM,\"measured_value\":\"21\"}]}" >/dev/null
need_ok "$(api PUT "/qc-inspections/$INSID/complete")" "池检判定"
need_ok "$(api PUT "/qc-inspections/$INSID/approve" '{"concession":false}')" "池检复核"
AB="$(api POST "/pool-batches/$PBID/abnormals" '{"type":"池液浑浊","description":"表面起膜","disposal":"换卤"}')"
need_ok "$AB" "登记在池异常"
ABID="$(getv "$AB" .data.id)"
BLOCK="$(api POST "/pool-batches/$PBID/outbound" '{"qty":100,"destination":"直接包装"}')"
[ "$(printf '%s' "$BLOCK" | jq -r .code)" != "200" ] || { echo "未关闭异常未拦截出池" >&2; exit 1; }
need_ok "$(api PUT "/pool-batches/abnormals/$ABID/approve" '{"result":"已换卤"}')" "异常审批关闭"
OUT="$(api POST "/pool-batches/$PBID/outbound" "{\"qty\":100,\"destination\":\"直接包装\",\"warehouse_id\":4,\"material_id\":10}")"
need_ok "$OUT" "出池转梅坯"
CC="$(getv "$OUT" .data.serial_no)"
MP="$(sqlite3 "$DB" "SELECT id FROM inventory_batches WHERE source_id=$PBID AND source_type='出池转梅坯' ORDER BY id DESC LIMIT 1;")"
[ -n "$MP" ] || { echo "出池未生成梅坯批次" >&2; exit 1; }

# 3. 工单 → 下达 → 领料 → 两道报工 → 过程检验 → 入库
WO="$(api POST /production-orders '{"product_id":10,"recipe_id":1,"plan_qty":100,"plan_start":"2026-12-10","plan_end":"2026-12-12"}')"
need_ok "$WO" "创建工单"
WID="$(getv "$WO" .data.id)"
need_ok "$(api PUT "/production-orders/$WID/status" '{"status":"已下达"}')" "下达工单"
need_ok "$(api POST "/production-orders/$WID/issue" '{"warehouse_id":4}')" "领料"
STEPS=($(api GET "/production-orders/$WID" | jq -r '.data.steps[].id'))
[ "${#STEPS[@]}" -ge 2 ] || { echo "工序模板不足 2 道" >&2; exit 1; }
R1="$(jq -cn --argjson sid "${STEPS[0]}" '{step_id:$sid,input_qty:100,output_qty:95}')"
need_ok "$(api POST "/production-orders/$WID/report" "$R1")" "首道报工"
R2="$(jq -cn --argjson sid "${STEPS[1]}" '{step_id:$sid,input_qty:95,output_qty:80}')"
need_ok "$(api POST "/production-orders/$WID/report" "$R2")" "末道报工"
WINS="$(api GET "/qc-inspections?source_type=work_order&source_id=$WID&page=1&page_size=20" | jq -r '.data.list[0].id')"
[ -n "$WINS" ] && [ "$WINS" != "null" ] || { echo "末道未自动发起过程检验" >&2; exit 1; }
api PUT "/qc-inspections/$WINS" "{\"values\":[{\"item_id\":$ITEM,\"measured_value\":\"20\"}]}" >/dev/null
need_ok "$(api PUT "/qc-inspections/$WINS/complete")" "过程检验判定"
need_ok "$(api PUT "/qc-inspections/$WINS/approve" '{"concession":false}')" "过程检验复核"
IN="$(api POST "/production-orders/$WID/inbound" '{"warehouse_id":4,"material_id":10,"qty":80}')"
need_ok "$IN" "工单入库"
RI="$(getv "$IN" .data.serial_no)"
MP2="$(sqlite3 "$DB" "SELECT id FROM inventory_batches WHERE source_no='$RI' ORDER BY id DESC LIMIT 1;")"
[ -n "$MP2" ] || { echo "入库未生成梅坯批次" >&2; exit 1; }

# 4. 不合格 → 冻结 → 降级放行
FAIL="$(api POST /qc-inspections "{\"type\":\"过程检验\",\"source_type\":\"inventory_batch\",\"source_id\":$MP2,\"batch_id\":$MP2,\"scheme_id\":2}")"
need_ok "$FAIL" "新建不合格检验"
FID="$(getv "$FAIL" .data.id)"
api PUT "/qc-inspections/$FID" "{\"values\":[{\"item_id\":$ITEM,\"measured_value\":\"9\"}]}" >/dev/null
need_ok "$(api PUT "/qc-inspections/$FID/complete")" "不合格判定"
ST="$(sqlite3 "$DB" "SELECT qc_status||'/'||stock_status||'/'||available_qty FROM inventory_batches WHERE id=$MP2;")"
[ "$ST" = "不合格/冻结/0" ] || { echo "不合格未冻结：$ST" >&2; exit 1; }
NC="$(api GET '/nonconformities?page=1&page_size=20' | jq -r --argjson b "$MP2" '.data.list[]|select(.batch_id==$b)|.id' | head -1)"
[ -n "$NC" ] || { echo "未生成不合格处置单" >&2; exit 1; }
need_ok "$(api PUT "/nonconformities/$NC/approve" '{"disposal":"降级","result":"降为二级梅坯"}')" "降级审批"
ST2="$(sqlite3 "$DB" "SELECT qc_status||'/'||stock_status||'/'||available_qty FROM inventory_batches WHERE id=$MP2;")"
[ "$ST2" = "让步接收/正常/80" ] || { echo "降级未放行：$ST2" >&2; exit 1; }
echo "SMOKE-I2 PASS：池批 ${PBID} → 出池 ${CC} → 工单 ${WID} → 入库 ${RI}；不合格冻结后降级放行 ${ST2}"
