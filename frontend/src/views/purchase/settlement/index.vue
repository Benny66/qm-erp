<template>
  <div>
    <el-card shadow="never">
      <div class="toolbar">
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
        <el-button v-permission="'settlements:create'" type="primary" @click="openCreate">新建结算</el-button>
      </div>

      <el-table :data="list" v-loading="loading" border>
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
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="{ row }">
            <el-button size="small" @click="openDetail(row)">详情</el-button>
            <el-button
              v-if="row.unpaid_amount > 0"
              v-permission="'settlements:pay'"
              size="small"
              type="primary"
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

      <el-form :model="createForm" label-width="100px" class="pay-form">
        <el-row :gutter="12">
          <el-col :span="12">
            <el-form-item label="结算金额">
              <span class="amount">{{ selectedTotal.toFixed(2) }} 元</span>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="本次付款">
              <el-input-number v-model="createForm.pay_amount" :min="0" :max="selectedTotal" :precision="2" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="付款方式">
              <el-select v-model="createForm.pay_method" style="width: 100%">
                <el-option label="现金" value="现金" />
                <el-option label="银行转账" value="银行转账" />
                <el-option label="微信" value="微信" />
                <el-option label="赊账" value="赊账" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="凭证号">
              <el-input v-model="createForm.voucher_no" />
            </el-form-item>
          </el-col>
        </el-row>
      </el-form>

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

        <div class="drawer-actions">
          <el-button
            v-if="detail.settlement?.unpaid_amount > 0"
            v-permission="'settlements:pay'"
            type="primary"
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
import { ElMessage } from 'element-plus'
import { usePagedList } from '@/composables/usePagedList'
import {
  getSettlementList, getSettlement, createSettlement, addSettlementPayment,
  getSupplierOptions, getReceiptList,
} from '@/api'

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
const createForm = reactive({ supplier_id: null, pay_amount: 0, pay_method: '现金', voucher_no: '' })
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
  Object.assign(createForm, { supplier_id: null, pay_amount: 0, pay_method: '现金', voucher_no: '' })
  pending.value = []
  selected.value = []
  createVisible.value = true
}

async function loadUnsettled(supplierId) {
  const res = await getReceiptList({ supplier_id: supplierId, settle_status: '未结算', status: '已入库', page_size: 100 })
  pending.value = res?.data?.list || []
  selected.value = []
  createForm.pay_amount = 0
}

async function submitCreate() {
  if (!createForm.supplier_id) return ElMessage.warning('请选择供应商')
  if (!selected.value.length) return ElMessage.warning('请勾选要结算的收购单')
  submitting.value = true
  try {
    await createSettlement({
      supplier_id: createForm.supplier_id,
      receipt_ids: selected.value.map((r) => r.id),
      pay_amount: createForm.pay_amount || 0,
      pay_method: createForm.pay_method,
      voucher_no: createForm.voucher_no,
    })
    ElMessage.success('结算成功')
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

async function openDetail(row) {
  const res = await getSettlement(row.id)
  detail.value = res.data
  detailVisible.value = true
}

const payVisible = ref(false)
const payTarget = ref(null)
const payForm = reactive({ amount: 0, pay_method: '现金', voucher_no: '' })

function openPay(row) {
  payTarget.value = row
  Object.assign(payForm, { amount: Number(row.unpaid_amount || 0), pay_method: '现金', voucher_no: '' })
  payVisible.value = true
}

async function submitPay() {
  if (!payForm.amount) return ElMessage.warning('请输入付款金额')
  submitting.value = true
  try {
    await addSettlementPayment(payTarget.value.id, { ...payForm })
    ElMessage.success('付款已登记')
    payVisible.value = false
    detailVisible.value = false
    fetch()
  } catch (e) {
    // 拦截器提示
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.toolbar { display: flex; align-items: center; gap: 8px; margin-bottom: 16px; flex-wrap: wrap; }
.spacer { flex: 1; }
.pager { margin-top: 16px; justify-content: flex-end; }
.pay-form { margin-top: 16px; }
.amount { font-weight: 600; color: #303133; }
.sub-title { margin: 18px 0 8px; font-size: 14px; color: #606266; }
.drawer-actions { margin-top: 16px; }
</style>
