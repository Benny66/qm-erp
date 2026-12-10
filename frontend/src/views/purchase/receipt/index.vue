<template>
  <div>
    <el-card shadow="never">
      <div class="toolbar" data-tour="receipt-filters">
        <el-input v-model="query.keyword" placeholder="单号 / 供应商 / 磅点" clearable style="width: 200px" @keyup.enter="search" />
        <el-select v-model="query.supplier_id" placeholder="全部供应商" clearable filterable style="width: 170px">
          <el-option v-for="s in suppliers" :key="s.id" :label="s.name" :value="s.id" />
        </el-select>
        <el-select v-model="query.status" placeholder="全部状态" clearable style="width: 130px">
          <el-option v-for="s in statuses" :key="s" :label="s" :value="s" />
        </el-select>
        <el-select v-model="query.conclusion" placeholder="全部结论" clearable style="width: 120px">
          <el-option v-for="s in conclusions" :key="s" :label="s" :value="s" />
        </el-select>
        <el-select v-model="query.settle_status" placeholder="结算状态" clearable style="width: 130px">
          <el-option v-for="s in settleStatuses" :key="s" :label="s" :value="s" />
        </el-select>
        <el-date-picker
          v-model="dateRange"
          type="daterange"
          value-format="YYYY-MM-DD"
          start-placeholder="开始日期"
          end-placeholder="结束日期"
          style="width: 240px"
        />
        <el-button type="primary" @click="search">查询</el-button>
        <el-button @click="resetAll">重置</el-button>
        <div class="spacer" />
        <el-button v-permission="'purchase_receipts:export'" data-tour="receipt-export" @click="handleExport">进货查验导出</el-button>
      </div>

      <el-table :data="list" v-loading="loading" border data-tour="receipt-table">
        <template #empty>
          <EmptyState
            illustration="purchase"
            size="sm"
            title="没有匹配的收购单"
            description="调整筛选条件，或在移动端完成开单后查看"
          />
        </template>
        <el-table-column prop="serial_no" label="收购单号" width="160" />
        <el-table-column label="收购时间" width="150">
          <template #default="{ row }">{{ formatTime(row.purchased_at) }}</template>
        </el-table-column>
        <el-table-column prop="point" label="磅点" width="110" />
        <el-table-column label="供应商/农户" min-width="140" show-overflow-tooltip>
          <template #default="{ row }">{{ row.supplier_name || row.supplier?.name || '-' }}</template>
        </el-table-column>
        <el-table-column prop="variety" label="品种" width="100" />
        <el-table-column prop="grade" label="等级" width="80" />
        <el-table-column prop="net_weight" label="净重(kg)" width="100" align="right" />
        <el-table-column prop="unit_price" label="单价" width="90" align="right" />
        <el-table-column prop="amount" label="金额(元)" width="110" align="right" />
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="statusType(row.status)" size="small">{{ row.status }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="结论" width="90">
          <template #default="{ row }">
            <el-tag :type="row.conclusion === '拒收' ? 'danger' : row.conclusion === '合格' ? 'success' : 'info'" size="small">
              {{ row.conclusion }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="大额" width="90">
          <template #default="{ row }">
            <el-tag v-if="row.large_weight_pending" type="warning" size="small">待审</el-tag>
            <el-tag v-else-if="row.large_weight_approved_at" type="success" size="small">已审</el-tag>
            <span v-else>-</span>
          </template>
        </el-table-column>
        <el-table-column prop="settle_status" label="结算" width="90" />
        <el-table-column label="操作" width="280" fixed="right">
          <template #default="{ row }">
            <el-button size="small" @click="openDetail(row)">详情</el-button>
            <el-button
              v-if="row.large_weight_pending"
              v-permission="'purchase_receipts:audit'"
              size="small"
              type="primary"
              @click="handleApproveWeight(row)"
            >
              大额审核
            </el-button>
            <el-button
              v-if="row.status === '已过磅'"
              v-permission="'purchase_receipts:audit'"
              size="small"
              type="primary"
              :disabled="row.large_weight_pending"
              @click="openInspect(row)"
            >
              验收
            </el-button>
            <el-button
              v-if="row.status === '已过磅' || row.status === '已拒收'"
              v-permission="'purchase_receipts:void'"
              size="small"
              type="danger"
              @click="handleVoid(row)"
            >
              作废
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <el-pagination
        class="pager"
        :current-page="page"
        :page-size="pageSize"
        :total="total"
        layout="total, sizes, prev, pager, next"
        :page-sizes="[10, 20, 50]"
        @current-change="handlePageChange"
        @size-change="handleSizeChange"
      />
    </el-card>

    <!-- 详情抽屉 -->
    <el-drawer v-model="detailVisible" title="收购单详情" size="520px">
      <template v-if="current">
        <el-descriptions :column="2" border size="small">
          <el-descriptions-item label="收购单号">{{ current.serial_no }}</el-descriptions-item>
          <el-descriptions-item label="批次号">{{ current.batch_no || '-' }}</el-descriptions-item>
          <el-descriptions-item label="收购时间">{{ formatTime(current.purchased_at) }}</el-descriptions-item>
          <el-descriptions-item label="磅点">{{ current.point }}</el-descriptions-item>
          <el-descriptions-item label="供应商">{{ current.supplier_name || '-' }}</el-descriptions-item>
          <el-descriptions-item label="品种/等级">{{ current.variety }} / {{ current.grade }}</el-descriptions-item>
          <el-descriptions-item label="毛重">{{ current.gross_weight }} kg</el-descriptions-item>
          <el-descriptions-item label="皮重">{{ current.tare_weight }} kg</el-descriptions-item>
          <el-descriptions-item label="扣杂">{{ current.impurity_weight }} kg</el-descriptions-item>
          <el-descriptions-item label="扣杂原因">{{ current.impurity_reason || '-' }}</el-descriptions-item>
          <el-descriptions-item label="净重">{{ current.net_weight }} kg</el-descriptions-item>
          <el-descriptions-item label="单价">{{ current.unit_price }} 元</el-descriptions-item>
          <el-descriptions-item label="金额">{{ current.amount }} 元</el-descriptions-item>
          <el-descriptions-item label="取价来源">{{ current.price_source }}</el-descriptions-item>
          <el-descriptions-item label="偏离度">{{ current.deviation_ratio }}%</el-descriptions-item>
          <el-descriptions-item label="改价待审">{{ current.price_pending_approval ? '是' : '否' }}</el-descriptions-item>
          <el-descriptions-item label="大额待审">{{ current.large_weight_pending ? '是' : '否' }}</el-descriptions-item>
          <el-descriptions-item label="大额审核人">{{ current.large_weight_approved_by_name || current.large_weight_approved_by || '-' }}</el-descriptions-item>
          <el-descriptions-item label="大额审核时间">{{ formatTime(current.large_weight_approved_at) }}</el-descriptions-item>
          <el-descriptions-item label="结算方式">{{ current.settle_type }}</el-descriptions-item>
          <el-descriptions-item label="结算状态">{{ current.settle_status }}</el-descriptions-item>
          <el-descriptions-item label="验收结论">{{ current.conclusion }}</el-descriptions-item>
          <el-descriptions-item label="拒收原因">{{ current.reject_reason || '-' }}</el-descriptions-item>
          <el-descriptions-item label="制单人">{{ current.created_by_name || current.created_by }}</el-descriptions-item>
          <el-descriptions-item label="验收人">{{ current.inspector_name || '-' }}</el-descriptions-item>
        </el-descriptions>

        <div v-if="current.price_pending_approval" class="hint warn">
          该单存在超阈值改价，验收需管理员审批放行。
        </div>
        <div v-if="current.large_weight_pending" class="hint warn">
          该单净重超过大额阈值，需主管审核净重后才能验收。
        </div>
        <div class="drawer-actions">
          <el-button
            v-if="current.large_weight_pending"
            v-permission="'purchase_receipts:audit'"
            type="primary"
            @click="handleApproveWeight(current)"
          >
            大额审核
          </el-button>
          <el-button
            v-if="current.status === '已过磅'"
            v-permission="'purchase_receipts:audit'"
            type="primary"
            :disabled="current.large_weight_pending"
            @click="openInspect(current)"
          >
            验收
          </el-button>
          <el-button
            v-if="current.status === '已过磅' || current.status === '已拒收'"
            v-permission="'purchase_receipts:void'"
            type="danger"
            @click="handleVoid(current)"
          >
            作废
          </el-button>
        </div>
      </template>
    </el-drawer>

    <!-- 验收弹窗 -->
    <el-dialog v-model="inspectVisible" title="收购验收" width="480px">
      <el-form :model="inspectForm" label-width="100px">
        <el-form-item label="验收结论" required>
          <el-radio-group v-model="inspectForm.conclusion">
            <el-radio label="合格" />
            <el-radio label="降级" />
            <el-radio label="拒收" />
          </el-radio-group>
        </el-form-item>
        <template v-if="inspectForm.conclusion !== '拒收'">
          <el-form-item label="入库仓库" required>
            <el-select v-model="inspectForm.warehouse_id" style="width: 100%" filterable>
              <el-option v-for="w in warehouses" :key="w.id" :label="w.name" :value="w.id" />
            </el-select>
          </el-form-item>
          <el-form-item v-if="inspectForm.conclusion === '降级'" label="降级等级" required>
            <el-select v-model="inspectForm.grade" style="width: 100%">
              <el-option v-for="g in grades" :key="g" :label="g" :value="g" />
            </el-select>
          </el-form-item>
        </template>
        <template v-else>
          <el-form-item label="拒收原因" required>
            <el-input v-model="inspectForm.reject_reason" type="textarea" :rows="2" />
          </el-form-item>
          <el-form-item label="处置方式" required>
            <el-input v-model="inspectForm.disposal" placeholder="如 退回农户、转不合格品隔离" />
          </el-form-item>
        </template>
        <el-form-item label="质检备注">
          <el-input v-model="inspectForm.remark" type="textarea" :rows="2" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="inspectVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="submitInspect">提交验收</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { reactive, ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { usePagedList } from '@/composables/usePagedList'
import { saveResponseFile } from '@/utils/file'
import {
  getReceiptList, getReceipt, inspectReceipt, voidReceipt, exportInspection, approveLargeWeight,
  getSupplierOptions, getWarehouseOptions,
} from '@/api'
import EmptyState from '@/components/EmptyState.vue'

const statuses = ['已过磅', '待检', '已入库', '已拒收', '已结算', '已作废']
const conclusions = ['待检', '合格', '降级', '拒收']
const settleStatuses = ['未结算', '部分结算', '已结算']
const grades = ['特级', '一级', '二级', '统果']

const dateRange = ref([])
const suppliers = ref([])
const warehouses = ref([])

const { list, total, loading, query, page, pageSize, fetch, search, reset, handlePageChange, handleSizeChange } =
  usePagedList({
    fetcher: (params) => getReceiptList({
      ...params,
      start: dateRange.value?.[0] || undefined,
      end: dateRange.value?.[1] || undefined,
    }),
    query: { keyword: '', supplier_id: '', status: '', conclusion: '', settle_status: '' },
  })

function resetAll() {
  dateRange.value = []
  reset()
}

const detailVisible = ref(false)
const current = ref(null)
const inspectVisible = ref(false)
const submitting = ref(false)
const inspectForm = reactive({ conclusion: '合格', warehouse_id: null, grade: '二级', reject_reason: '', disposal: '', remark: '' })

onMounted(async () => {
  const [s, w] = await Promise.all([getSupplierOptions(), getWarehouseOptions()])
  suppliers.value = Array.isArray(s?.data) ? s.data : s?.data?.list || []
  warehouses.value = Array.isArray(w?.data) ? w.data : w?.data?.list || []
  if (warehouses.value.length) inspectForm.warehouse_id = warehouses.value[0].id
  fetch()
})

function formatTime(v) {
  return v ? String(v).replace('T', ' ').slice(0, 16) : '-'
}

function statusType(s) {
  return { 已过磅: 'warning', 已入库: 'success', 已拒收: 'danger', 已作废: 'info', 已结算: 'success' }[s] || 'info'
}

async function openDetail(row) {
  const res = await getReceipt(row.id)
  current.value = res.data
  detailVisible.value = true
}

function openInspect(row) {
  if (row.large_weight_pending) {
    ElMessage.warning('该单为大额收购，请先完成主管审核')
    return
  }
  current.value = row
  Object.assign(inspectForm, {
    conclusion: '合格', warehouse_id: warehouses.value[0]?.id || null, grade: '二级',
    reject_reason: '', disposal: '', remark: '',
  })
  inspectVisible.value = true
}

function handleApproveWeight(row) {
  ElMessageBox.prompt(`确认 ${row.serial_no} 净重 ${row.net_weight}kg，批准进入验收？`, '大额收购审核', {
    inputPlaceholder: '审核意见（可选）',
    type: 'warning',
  }).then(async ({ value }) => {
    await approveLargeWeight(row.id, { reason: value || '' })
    ElMessage.success('大额审核已通过')
    detailVisible.value = false
    fetch()
  }).catch(() => {})
}

async function submitInspect() {
  if (inspectForm.conclusion === '拒收' && !inspectForm.reject_reason) return ElMessage.warning('请填写拒收原因')
  if (inspectForm.conclusion === '拒收' && !inspectForm.disposal) return ElMessage.warning('请填写拒收处置方式')
  if (inspectForm.conclusion !== '拒收' && !inspectForm.warehouse_id) return ElMessage.warning('请选择入库仓库')
  submitting.value = true
  try {
    await inspectReceipt(current.value.id, { ...inspectForm })
    ElMessage.success('验收完成')
    inspectVisible.value = false
    detailVisible.value = false
    fetch()
  } catch (e) {
    // 拦截器已提示
  } finally {
    submitting.value = false
  }
}

function handleVoid(row) {
  ElMessageBox.prompt('作废需填写原因，作废后不可恢复。', `作废 ${row.serial_no}`, {
    inputPlaceholder: '作废原因',
    inputValidator: (v) => (v ? true : '请填写作废原因'),
    type: 'warning',
  }).then(async ({ value }) => {
    await voidReceipt(row.id, { reason: value })
    ElMessage.success('已作废')
    detailVisible.value = false
    fetch()
  }).catch(() => {})
}

async function handleExport() {
  if (!dateRange.value?.length) return ElMessage.warning('请先选择日期区间')
  const res = await exportInspection({ start: dateRange.value[0], end: dateRange.value[1] })
  saveResponseFile(res, `进货查验记录_${dateRange.value[0]}_${dateRange.value[1]}.xlsx`)
}
</script>

<style scoped>
.toolbar { display: flex; align-items: center; gap: 8px; margin-bottom: 16px; flex-wrap: wrap; }
.spacer { flex: 1; }
.pager { margin-top: 16px; justify-content: flex-end; }
.hint { margin-top: 12px; font-size: 13px; }
.hint.warn { color: #e6a23c; }
.drawer-actions { margin-top: 16px; display: flex; gap: 8px; }
</style>
