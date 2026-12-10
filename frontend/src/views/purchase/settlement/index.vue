<template>
  <div>
    <el-card shadow="never">
      <div class="toolbar" data-tour="settlement-filters">
        <el-select v-model="query.supplier_id" placeholder="全部供应商" clearable filterable style="width: 180px">
          <el-option v-for="s in suppliers" :key="s.id" :label="s.name" :value="s.id" />
        </el-select>
        <el-select v-model="query.status" placeholder="全部状态" clearable style="width: 120px">
          <el-option v-for="s in statuses" :key="s" :label="s" :value="s" />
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
        <el-button v-permission="'settlements:create'" data-tour="settlement-create" type="primary" @click="openCreate">新建结算</el-button>
      </div>

      <el-table :data="list" v-loading="loading" border data-tour="settlement-table">
        <template #empty>
          <EmptyState
            illustration="settlement"
            size="sm"
            title="暂无待结算单据"
            description="收购单完成验收后，会自动进入结算流程"
          />
        </template>
        <el-table-column prop="serial_no" label="结算单号" width="160" />
        <el-table-column label="结算日期" width="120">
          <template #default="{ row }">{{ String(row.created_at || '').slice(0, 10) }}</template>
        </el-table-column>
        <el-table-column label="供应商" min-width="150" show-overflow-tooltip>
          <template #default="{ row }">{{ row.supplier_name || '-' }}</template>
        </el-table-column>
        <el-table-column prop="total_amount" label="结算金额" width="120" align="right" />
        <el-table-column prop="paid_amount" label="已付" width="110" align="right" />
        <el-table-column prop="unpaid_amount" label="未付" width="110" align="right" />
        <el-table-column prop="pay_method" label="付款方式" width="120" />
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === '已结算' ? 'success' : row.status === '部分结算' ? 'warning' : 'info'" size="small">
              {{ row.status }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="审核" width="100">
          <template #default="{ row }">
            <el-tag :type="row.audit_status === '已审核' ? 'success' : 'warning'" size="small">
              {{ row.audit_status || '待审核' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="240" fixed="right">
          <template #default="{ row }">
            <el-button size="small" @click="openDetail(row)">详情</el-button>
            <el-button
              v-if="row.audit_status !== '已审核'"
              v-permission="'settlements:audit'"
              size="small"
              type="primary"
              @click="handleAudit(row)"
            >
              审核
            </el-button>
            <el-button
              v-if="row.unpaid_amount > 0"
              v-permission="'settlements:pay'"
              size="small"
              type="primary"
              :disabled="row.audit_status !== '已审核'"
              @click="openPay(row)"
            >
              付款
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

    <!-- 新建结算 -->
    <el-dialog v-model="createVisible" title="新建结算" width="760px">
      <el-form label-width="100px">
        <el-form-item label="供应商" required>
          <el-select v-model="createForm.supplier_id" filterable style="width: 100%" @change="loadUnsettled">
            <el-option v-for="s in suppliers" :key="s.id" :label="s.name" :value="s.id" />
          </el-select>
        </el-form-item>
      </el-form>

      <el-table
        ref="pendingTable"
        :data="pending"
        border
        max-height="320"
        @selection-change="(rows) => (selected = rows)"
      >
        <el-table-column type="selection" width="44" />
        <el-table-column prop="serial_no" label="收购单号" width="160" />
        <el-table-column label="日期" width="110">
          <template #default="{ row }">{{ String(row.purchased_at || '').slice(0, 10) }}</template>
        </el-table-column>
        <el-table-column prop="variety" label="品种" width="90" />
        <el-table-column prop="amount" label="金额(元)" width="110" align="right" />
      </el-table>

      <div class="create-total">已选 {{ selected.length }} 单，合计 {{ selectedTotal.toFixed(2) }} 元</div>
      <el-alert
        type="info"
        :closable="false"
        show-icon
        title="提交后为「待审核」，审核通过后才能登记付款；制单人与审核人需分离。"
        class="create-hint"
      />

      <template #footer>
        <el-button @click="createVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="submitCreate">提交结算</el-button>
      </template>
    </el-dialog>

    <!-- 详情 -->
    <el-drawer v-model="detailVisible" title="结算单详情" size="560px">
      <template v-if="detail">
        <el-descriptions :column="2" border size="small">
          <el-descriptions-item label="结算单号">{{ detail.settlement?.serial_no }}</el-descriptions-item>
          <el-descriptions-item label="状态">{{ detail.settlement?.status }}</el-descriptions-item>
          <el-descriptions-item label="审核状态">{{ detail.settlement?.audit_status || '待审核' }}</el-descriptions-item>
          <el-descriptions-item label="审核人">{{ detail.settlement?.audited_by_name || detail.settlement?.audited_by || '-' }}</el-descriptions-item>
          <el-descriptions-item label="供应商">{{ detail.settlement?.supplier_name || '-' }}</el-descriptions-item>
          <el-descriptions-item label="付款方式">{{ detail.settlement?.pay_method || '-' }}</el-descriptions-item>
          <el-descriptions-item label="结算金额">{{ detail.settlement?.total_amount }}</el-descriptions-item>
          <el-descriptions-item label="已付">{{ detail.settlement?.paid_amount }}</el-descriptions-item>
          <el-descriptions-item label="未付">{{ detail.settlement?.unpaid_amount }}</el-descriptions-item>
          <el-descriptions-item label="凭证号">{{ detail.settlement?.voucher_no || '-' }}</el-descriptions-item>
        </el-descriptions>

        <h4 class="sub-title">结算明细</h4>
        <el-table :data="detail.items || []" border size="small">
          <el-table-column prop="receipt_no" label="收购单号" min-width="150" />
          <el-table-column prop="amount" label="金额(元)" width="110" align="right" />
        </el-table>

        <h4 class="sub-title">付款凭证</h4>
        <el-alert
          v-if="detail.settlement?.paid_amount > 0 && !attachments.length"
          type="warning"
          :closable="false"
          show-icon
          title="已登记付款但未上传凭证，请补传"
          class="voucher-warn"
        />
        <div class="attachment-list">
          <div v-for="f in attachments" :key="f.id" class="attachment-row">
            <el-link type="primary" @click="handleDownload(f)">{{ f.file_name }}</el-link>
            <span class="muted">{{ (f.file_size / 1024).toFixed(1) }} KB</span>
          </div>
          <span v-if="!attachments.length" class="muted">暂无凭证</span>
        </div>
        <el-upload
          v-if="detail.settlement?.paid_amount > 0"
          v-permission="'settlements:pay'"
          :show-file-list="false"
          :http-request="handleUploadVoucher"
          accept=".jpg,.jpeg,.png,.pdf"
          class="upload-inline"
        >
          <el-button size="small">上传凭证</el-button>
        </el-upload>

        <div class="drawer-actions">
          <el-button
            v-if="detail.settlement?.audit_status !== '已审核'"
            v-permission="'settlements:audit'"
            type="primary"
            @click="handleAudit(detail.settlement)"
          >
            审核
          </el-button>
          <el-button
            v-if="detail.settlement?.unpaid_amount > 0"
            v-permission="'settlements:pay'"
            type="primary"
            :disabled="detail.settlement?.audit_status !== '已审核'"
            @click="openPay(detail.settlement)"
          >
            登记付款
          </el-button>
        </div>
      </template>
    </el-drawer>

    <!-- 付款 -->
    <el-dialog v-model="payVisible" title="登记付款" width="420px">
      <el-form label-width="90px">
        <el-form-item label="未付金额">{{ payTarget?.unpaid_amount }} 元</el-form-item>
        <el-form-item label="本次付款" required>
          <el-input-number v-model="payForm.amount" :min="0.01" :max="payTarget?.unpaid_amount" :precision="2" style="width: 100%" />
        </el-form-item>
        <el-form-item label="付款方式">
          <el-select v-model="payForm.pay_method" style="width: 100%">
            <el-option label="现金" value="现金" />
            <el-option label="银行转账" value="银行转账" />
            <el-option label="微信" value="微信" />
          </el-select>
        </el-form-item>
        <el-form-item label="凭证号">
          <el-input v-model="payForm.voucher_no" />
        </el-form-item>
        <el-form-item label="付款凭证">
          <el-upload
            :auto-upload="false"
            :show-file-list="true"
            :limit="5"
            :on-change="handlePayFileChange"
            :on-remove="handlePayFileRemove"
            accept=".jpg,.jpeg,.png,.pdf"
          >
            <el-button size="small">选择文件</el-button>
          </el-upload>
          <div class="muted">可选，付款登记成功后自动上传，作为结算付款凭证。</div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="payVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="submitPay">确认付款</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { computed, reactive, ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { usePagedList } from '@/composables/usePagedList'
import { toUploadFormData } from '@/utils/file'
import {
  getSettlementList, getSettlement, createSettlement, auditSettlement, addSettlementPayment,
  getSupplierOptions, getReceiptList, getAttachments, uploadAttachment, downloadAttachment,
} from '@/api'
import EmptyState from '@/components/EmptyState.vue'

const statuses = ['未结算', '部分结算', '已结算']
const suppliers = ref([])
const dateRange = ref([])

const { list, total, loading, query, page, pageSize, fetch, search, reset, handlePageChange, handleSizeChange } =
  usePagedList({
    fetcher: (params) => getSettlementList({
      ...params,
      start: dateRange.value?.[0] || undefined,
      end: dateRange.value?.[1] || undefined,
    }),
    query: { supplier_id: '', status: '' },
  })

function resetAll() {
  dateRange.value = []
  reset()
}

const createVisible = ref(false)
const createForm = reactive({ supplier_id: null })
const pending = ref([])
const selected = ref([])
const submitting = ref(false)

const selectedTotal = computed(() => selected.value.reduce((sum, r) => sum + Number(r.amount || 0), 0))

onMounted(async () => {
  const res = await getSupplierOptions()
  suppliers.value = Array.isArray(res?.data) ? res.data : res?.data?.list || []
  fetch()
})

function openCreate() {
  Object.assign(createForm, { supplier_id: null })
  pending.value = []
  selected.value = []
  createVisible.value = true
}

async function loadUnsettled(supplierId) {
  const res = await getReceiptList({ supplier_id: supplierId, settle_status: '未结算', status: '已入库', page_size: 100 })
  pending.value = res?.data?.list || []
  selected.value = []
}

async function submitCreate() {
  if (!createForm.supplier_id) return ElMessage.warning('请选择供应商')
  if (!selected.value.length) return ElMessage.warning('请勾选要结算的收购单')
  submitting.value = true
  try {
    await createSettlement({
      supplier_id: createForm.supplier_id,
      receipt_ids: selected.value.map((r) => r.id),
    })
    ElMessage.success('结算单已创建，待审核')
    createVisible.value = false
    fetch()
  } catch (e) {
    // 拦截器提示
  } finally {
    submitting.value = false
  }
}

const detailVisible = ref(false)
const detail = ref(null)
const attachments = ref([])

async function loadAttachments(settlementId) {
  const res = await getAttachments({ owner_type: 'settlement_payment', owner_id: settlementId })
  attachments.value = Array.isArray(res?.data) ? res.data : []
}

async function openDetail(row) {
  const res = await getSettlement(row.id)
  detail.value = res.data
  attachments.value = []
  await loadAttachments(row.id)
  detailVisible.value = true
}

function handleAudit(row) {
  ElMessageBox.prompt(`确认审核结算单 ${row.serial_no}（${row.total_amount} 元）？`, '结算审核', {
    inputPlaceholder: '审核意见（可选）',
    type: 'warning',
  }).then(async ({ value }) => {
    await auditSettlement(row.id, { reason: value || '' })
    ElMessage.success('审核通过')
    detailVisible.value = false
    fetch()
  }).catch(() => {})
}

const payVisible = ref(false)
const payTarget = ref(null)
const payForm = reactive({ amount: 0, pay_method: '现金', voucher_no: '' })
const payFiles = ref([])

function openPay(row) {
  if (row.audit_status !== '已审核') {
    ElMessage.warning('结算单审核通过后才能付款')
    return
  }
  payTarget.value = row
  payFiles.value = []
  Object.assign(payForm, { amount: Number(row.unpaid_amount || 0), pay_method: '现金', voucher_no: '' })
  payVisible.value = true
}

function handlePayFileChange(file) {
  if (file.raw) payFiles.value.push(file.raw)
}

function handlePayFileRemove(file) {
  payFiles.value = payFiles.value.filter((f) => f.name !== file.name)
}

async function uploadPayVouchers(settlementId) {
  let failed = 0
  for (const file of payFiles.value) {
    try {
      await uploadAttachment(toUploadFormData(file, {
        owner_type: 'settlement_payment',
        owner_id: settlementId,
      }))
    } catch (e) {
      failed++
    }
  }
  return failed
}

async function submitPay() {
  if (!payForm.amount) return ElMessage.warning('请输入付款金额')
  submitting.value = true
  try {
    await addSettlementPayment(payTarget.value.id, { ...payForm })
    const failed = await uploadPayVouchers(payTarget.value.id)
    if (failed) {
      ElMessage.warning(`付款已登记，${failed} 个凭证上传失败，请到详情补传`)
    } else {
      ElMessage.success(payFiles.value.length ? '付款已登记，凭证已上传' : '付款已登记')
    }
    payVisible.value = false
    detailVisible.value = false
    fetch()
  } catch (e) {
    // 拦截器提示
  } finally {
    submitting.value = false
  }
}

async function handleUploadVoucher(option) {
  const sid = detail.value?.settlement?.id
  if (!sid) return
  await uploadAttachment(toUploadFormData(option.file, {
    owner_type: 'settlement_payment',
    owner_id: sid,
  }))
  ElMessage.success('凭证已上传')
  await loadAttachments(sid)
}

async function handleDownload(file) {
  const res = await downloadAttachment(file.id)
  const url = URL.createObjectURL(new Blob([res.data]))
  const a = document.createElement('a')
  a.href = url
  a.download = file.file_name
  a.click()
  URL.revokeObjectURL(url)
}
</script>

<style scoped>
.toolbar { display: flex; align-items: center; gap: 8px; margin-bottom: 16px; flex-wrap: wrap; }
.spacer { flex: 1; }
.pager { margin-top: 16px; justify-content: flex-end; }
.create-total { margin: 12px 0 8px; font-weight: 600; }
.create-hint { margin-bottom: 8px; }
.muted { color: #909399; font-size: 12px; }
.voucher-warn { margin-bottom: 10px; }
.attachment-list { margin-bottom: 8px; }
.attachment-row { display: flex; gap: 12px; align-items: center; padding: 4px 0; }
.upload-inline { margin-bottom: 8px; }
.pay-form { margin-top: 16px; }
.amount { font-weight: 600; color: #303133; }
.sub-title { margin: 18px 0 8px; font-size: 14px; color: #606266; }
.drawer-actions { margin-top: 16px; }
</style>
