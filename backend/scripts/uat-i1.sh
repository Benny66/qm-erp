#!/usr/bin/env bash
# UAT-01 自动化演练：200 单开单/验收（20 拒收、10 降级）、进货查验全量导出、结算金额对账。
# 临时 db + 随机端口，不碰开发库；失败即退出并打印响应。
set -euo pipefail

if ! command -v jq >/dev/null 2>&1; then
  echo "❌ 需要 jq 解析响应（macOS: brew install jq）" >&2
  exit 1
fi

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BACKEND_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
TMP_DIR="$(mktemp -d /tmp/qm_uat_i1_XXXXXX)"
DB_FILE="$TMP_DIR/uat.db"
BIN_FILE="$TMP_DIR/server"
SERVER_LOG="$TMP_DIR/server.log"
PORT="$((20000 + RANDOM % 20000))"
BASE_URL="http://127.0.0.1:${PORT}"
SERVER_PID=""
TOKEN=""
TODAY="$(date +%F)"
RUN_ID="$(date +%s)"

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

num_eq() {
  python3 -c "import sys; sys.exit(0 if abs(float(sys.argv[1])-float(sys.argv[2]))<0.005 else 1)" "$1" "$2"
}

echo "==> 构建后端..."
(cd "$BACKEND_DIR" && go build -o "$BIN_FILE" .)

echo "==> 启动服务（端口 ${PORT}，临时 db）..."
QM_ERP_SERVER_PORT="$PORT" QM_ERP_DB_DSN="$DB_FILE" QM_ERP_GIN_MODE=release \
  "$BIN_FILE" >"$SERVER_LOG" 2>&1 &
SERVER_PID=$!

for _ in $(seq 1 40); do
  if curl -sf "$BASE_URL/api/system/info" >/dev/null 2>&1; then break; fi
  sleep 0.5
done

echo "==> 登录 admin..."
LOGIN="$(curl -sf -X POST "$BASE_URL/api/auth/login" -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"admin123"}')"
TOKEN="$(echo "$LOGIN" | jq -r '.data.token // empty')"
[[ -n "$TOKEN" ]] || fail "登录失败" "$LOGIN"

echo "==> 建物料 / 供应商 / 仓库 / 当日价格..."
MAT="$(api POST /materials '{"name":"UAT青梅鲜果","category":"鲜果","variety":"青竹梅","base_unit":"kg","status":1}')"
MID="$(echo "$MAT" | jq -r '.data.id // empty')"
SUP="$(api POST /suppliers '{"name":"UAT高埔农户","type":"农户","origin":"普宁","settle_type":"现款","assessment_status":"合格","contact":"UAT","phone":"13800000000","address":"普宁高埔","status":1}')"
SID="$(echo "$SUP" | jq -r '.data.id // empty')"
WH="$(api POST /warehouses '{"code":"WHUAT","name":"UAT原料库","type":"原料库","status":1}')"
WID="$(echo "$WH" | jq -r '.data.id // empty')"
[[ -n "$MID" && -n "$SID" && -n "$WID" ]] || fail "主数据创建失败" "$MAT $SUP $WH"

PRICE="$(api POST /purchase-prices "{\"effective_date\":\"${TODAY}T00:00:00+08:00\",\"items\":[{\"variety\":\"青竹梅\",\"grade\":\"一级\",\"unit_price\":5.2,\"deviation_threshold\":10}]}")"
PID="$(echo "$PRICE" | jq -r '.data.id // empty')"
[[ -n "$PID" ]] || fail "建价格表失败" "$PRICE"
api PUT "/purchase-prices/$PID/submit" >/dev/null
APPROVE="$(api PUT "/purchase-prices/$PID/approve")"
[[ "$(echo "$APPROVE" | jq -r '.code')" == "200" ]] || fail "价格审批失败" "$APPROVE"

echo "==> 连续开单 200 单（20 拒收 / 10 降级 / 170 合格）..."
QUALIFIED_IDS="[]"
QUALIFIED_AMOUNT="0"
SERIALS_FILE="$TMP_DIR/serials.txt"
: >"$SERIALS_FILE"
for i in $(seq 1 200); do
  NET=$((100 + i % 5))
  GROSS=$((NET + 2))
  BODY="{\"client_uuid\":\"uat-${RUN_ID}-${i}\",\"point\":\"高埔磅点\",\"supplier_id\":$SID,\"material_id\":$MID,\"variety\":\"青竹梅\",\"grade\":\"一级\",\"gross_weight\":$GROSS,\"tare_weight\":2,\"settle_type\":\"现款\"}"
  R="$(api POST /purchase-receipts "$BODY")"
  [[ "$(echo "$R" | jq -r '.code')" == "200" ]] || fail "第 $i 单开单失败" "$R"
  RID="$(echo "$R" | jq -r '.data.id')"
  NET_ACT="$(echo "$R" | jq -r '.data.net_weight')"
  AMT="$(echo "$R" | jq -r '.data.amount')"
  [[ "$NET_ACT" == "$NET" ]] || fail "第 $i 单净重应为 ${NET}，实际 ${NET_ACT}" "$R"
  EXPECT_AMT="$(python3 -c "print($NET*5.2)")"
  num_eq "$AMT" "$EXPECT_AMT" || fail "第 $i 单金额应为 ${EXPECT_AMT}，实际 ${AMT}" "$R"
  echo "$(echo "$R" | jq -r '.data.serial_no')" >>"$SERIALS_FILE"

  if [[ $i -le 20 ]]; then
    INS="$(api PUT "/purchase-receipts/$RID/inspect" '{"conclusion":"拒收","reject_reason":"UAT 拒收演练","disposal":"退回农户"}')"
    [[ "$(echo "$INS" | jq -r '.data.status')" == "已拒收" ]] || fail "第 $i 单拒收状态错误" "$INS"
  else
    if [[ $i -le 30 ]]; then
      CONC="降级"
    else
      CONC="合格"
    fi
    INS="$(api PUT "/purchase-receipts/$RID/inspect" "{\"conclusion\":\"$CONC\",\"warehouse_id\":$WID}")"
    [[ "$(echo "$INS" | jq -r '.data.status')" == "已入库" ]] || fail "第 $i 单验收失败" "$INS"
    QUALIFIED_IDS="$(echo "$QUALIFIED_IDS" | jq --argjson id "$RID" '. + [$id]')"
    QUALIFIED_AMOUNT="$(python3 -c "print(f'{$QUALIFIED_AMOUNT+$AMT:.2f}')")"
  fi
done

LIST_PATH="/purchase-receipts?page=1&page_size=500&supplier_id=$SID"
TOTAL="$(api GET "$LIST_PATH" | jq -r '.data.total')"
[[ "$TOTAL" == "200" ]] || fail "收购单总数应为 200，实际 $TOTAL" ""
UNIQ="$(sort -u "$SERIALS_FILE" | wc -l | tr -d ' ')"
[[ "$UNIQ" == "200" ]] || fail "单号应唯一 200 个，实际 $UNIQ" ""
REJECTED="$(api GET "/purchase-receipts?page=1&page_size=1&supplier_id=$SID&status=%E5%B7%B2%E6%8B%92%E6%94%B6" | jq -r '.data.total')"
[[ "$REJECTED" == "20" ]] || fail "拒收单应为 20，实际 $REJECTED" ""
echo "✅ 200 单开单/验收通过：单号唯一 200，拒收 20，非拒收 180"

echo "==> 进货查验全量导出并核对行数..."
HTTP_CODE="$(curl -sS -o "$TMP_DIR/inspection.xlsx" -w '%{http_code}' \
  -H "Authorization: Bearer $TOKEN" \
  "$BASE_URL/api/purchase-receipts/export/inspection?start=$TODAY&end=$TODAY")"
[[ "$HTTP_CODE" == "200" ]] || fail "导出失败 HTTP $HTTP_CODE" ""
python3 - "$TMP_DIR/inspection.xlsx" <<'PY'
import sys, zipfile, xml.etree.ElementTree as ET
ns = {'m': 'http://schemas.openxmlformats.org/spreadsheetml/2006/main'}
z = zipfile.ZipFile(sys.argv[1])
shared = []
if 'xl/sharedStrings.xml' in z.namelist():
    root = ET.fromstring(z.read('xl/sharedStrings.xml'))
    for si in root.findall('m:si', ns):
        shared.append(''.join(t.text or '' for t in si.iter('{http://schemas.openxmlformats.org/spreadsheetml/2006/main}t')))
sheet = ET.fromstring(z.read('xl/worksheets/sheet1.xml'))
rows = list(sheet.find('m:sheetData', ns))
header = []
for c in rows[0]:
    v = c.find('m:v', ns)
    val = v.text if v is not None else ''
    if c.get('t') == 's' and val != '':
        val = shared[int(val)]
    header.append(val)
required = ['收购单号', '进货日期', '供应商名称', '联系方式', '物料名称', '数量(kg)', '批次号', '验收结论', '扣杂(kg)']
missing = [h for h in required if h not in header]
if missing:
    raise SystemExit(f'导出缺列: {missing}; 实际列: {header}')
data_rows = len(rows) - 1
if data_rows != 200:
    raise SystemExit(f'导出数据行应为 200，实际 {data_rows}')
print(f'✅ 导出核对通过：列齐全，数据行 {data_rows}')
PY

echo "==> 结算金额对账（180 单一次结算，分两次付款）..."
SETTLE_BODY="$(jq -n --argjson sid "$SID" --argjson ids "$QUALIFIED_IDS" '{supplier_id:$sid, receipt_ids:$ids, pay_method:"现金"}')"
SET="$(api POST /settlements "$SETTLE_BODY")"
SET_ID="$(echo "$SET" | jq -r '.data.id // empty')"
[[ -n "$SET_ID" ]] || fail "建结算单失败" "$SET"
SET_TOTAL="$(echo "$SET" | jq -r '.data.total_amount')"
num_eq "$SET_TOTAL" "$QUALIFIED_AMOUNT" || fail "结算合计应=${QUALIFIED_AMOUNT}，实际 ${SET_TOTAL}" "$SET"
[[ "$(echo "$SET" | jq -r '.data.audit_status')" == "待审核" ]] || fail "新建结算应为待审核" "$SET"
UNPAID="$(echo "$SET" | jq -r '.data.unpaid_amount')"
num_eq "$UNPAID" "$QUALIFIED_AMOUNT" || fail "新建结算未付应=${QUALIFIED_AMOUNT}，实际 ${UNPAID}" "$SET"
AUDIT="$(api PUT "/settlements/$SET_ID/audit" '{"reason":"UAT 结算审核"}')"
[[ "$(echo "$AUDIT" | jq -r '.code')" == "200" ]] || fail "结算审核失败" "$AUDIT"
PARTIAL=1
PAY="$(api PUT "/settlements/$SET_ID/payments" "{\"amount\":$PARTIAL,\"method\":\"现金\"}")"
[[ "$(echo "$PAY" | jq -r '.code')" == "200" ]] || fail "部分付款失败" "$PAY"
DETAIL_PARTIAL="$(api GET "/settlements/$SET_ID")"
EXPECT_UNPAID="$(python3 -c "print(f'{$QUALIFIED_AMOUNT-$PARTIAL:.2f}')")"
num_eq "$(echo "$DETAIL_PARTIAL" | jq -r '.data.settlement.unpaid_amount')" "$EXPECT_UNPAID" || fail "部分付款后未付应=${EXPECT_UNPAID}" "$DETAIL_PARTIAL"
PAY="$(api PUT "/settlements/$SET_ID/payments" "{\"amount\":$EXPECT_UNPAID,\"method\":\"现金\"}")"
[[ "$(echo "$PAY" | jq -r '.code')" == "200" ]] || fail "付清失败" "$PAY"
DETAIL="$(api GET "/settlements/$SET_ID")"
[[ "$(echo "$DETAIL" | jq -r '.data.settlement.status')" == "已结算" ]] || fail "付清后应为已结算" "$DETAIL"
[[ "$(echo "$DETAIL" | jq -r '.data.settlement.unpaid_amount')" == "0" ]] || fail "付清后未付应为 0" "$DETAIL"
[[ "$(echo "$DETAIL" | jq -r '.data.items | length')" == "180" ]] || fail "结算明细应为 180 行" "$DETAIL"
SET_LIST_PATH="/settlements?page=1&page_size=100&supplier_id=$SID"
SET_SUM="$(api GET "$SET_LIST_PATH" | jq '[.data.list[] | .total_amount] | add')"
num_eq "$SET_SUM" "$QUALIFIED_AMOUNT" || fail "结算单合计应=${QUALIFIED_AMOUNT}，实际 ${SET_SUM}" ""
SETTLED_COUNT="$(api GET "/purchase-receipts?page=1&page_size=1&supplier_id=$SID&status=%E5%B7%B2%E7%BB%93%E7%AE%97" | jq -r '.data.total')"
[[ "$SETTLED_COUNT" == "180" ]] || fail "已结算单应为 180，实际 $SETTLED_COUNT" ""
echo "✅ 结算对账通过：合计 ${QUALIFIED_AMOUNT} 元，审核后部分付款再付清，180 单全部已结算"

echo "==> 大额收购审核门禁..."
LARGE_BODY="{\"client_uuid\":\"uat-large-${RUN_ID}\",\"point\":\"高埔磅点\",\"supplier_id\":$SID,\"material_id\":$MID,\"variety\":\"青竹梅\",\"grade\":\"一级\",\"gross_weight\":6002,\"tare_weight\":2,\"settle_type\":\"现款\"}"
LARGE="$(api POST /purchase-receipts "$LARGE_BODY")"
LARGE_ID="$(echo "$LARGE" | jq -r '.data.id // empty')"
[[ -n "$LARGE_ID" ]] || fail "大额开单失败" "$LARGE"
[[ "$(echo "$LARGE" | jq -r '.data.large_weight_pending')" == "true" ]] || fail "6000kg 应进入大额待审" "$LARGE"
BLOCK="$(api PUT "/purchase-receipts/$LARGE_ID/inspect" "{\"conclusion\":\"合格\",\"warehouse_id\":$WID}")"
[[ "$(echo "$BLOCK" | jq -r '.code')" == "400" ]] || fail "大额待审应禁止验收" "$BLOCK"
APPROVE_W="$(api PUT "/purchase-receipts/$LARGE_ID/approve-weight" '{"reason":"UAT 大额复核"}')"
[[ "$(echo "$APPROVE_W" | jq -r '.code')" == "200" ]] || fail "大额审核失败" "$APPROVE_W"
INSPECT_W="$(api PUT "/purchase-receipts/$LARGE_ID/inspect" "{\"conclusion\":\"合格\",\"warehouse_id\":$WID}")"
[[ "$(echo "$INSPECT_W" | jq -r '.code')" == "200" ]] || fail "大额审核后验收失败" "$INSPECT_W"
echo "✅ 大额审核通过：待审拦截 → 主管放行 → 验收成功"

echo "==> 审批动作审计留痕..."
PRICE_AUDIT="$(api GET "/audit/changes?entity=purchase_price&page=1&page_size=1")"
[[ "$(echo "$PRICE_AUDIT" | jq -r '.data.total')" -ge 1 ]] || fail "价格审核未写审计" "$PRICE_AUDIT"
LARGE_SERIAL="$(api GET "/purchase-receipts/$LARGE_ID" | jq -r '.data.serial_no')"
LARGE_AUDIT="$(api GET "/audit/changes?doc_no=$LARGE_SERIAL&page=1&page_size=20")"
[[ "$(echo "$LARGE_AUDIT" | jq -r '.data.total')" -ge 2 ]] || fail "大额单应至少有开单/验收/大额审核审计" "$LARGE_AUDIT"
SET_SERIAL="$(api GET "/settlements/$SET_ID" | jq -r '.data.settlement.serial_no')"
SET_AUDIT="$(api GET "/audit/changes?doc_no=$SET_SERIAL&page=1&page_size=20")"
[[ "$(echo "$SET_AUDIT" | jq -r '.data.total')" -ge 4 ]] || fail "结算单应至少有创建/审核/两次付款审计" "$SET_AUDIT"
echo "✅ 审计留痕通过：价格审核 / 大额开单验收审核 / 结算创建审核付款"

echo "✅ UAT-01 自动化演练全部通过（200 单 / 导出 200 行 / 结算审核付款 / 大额门禁 / 审计留痕）"
