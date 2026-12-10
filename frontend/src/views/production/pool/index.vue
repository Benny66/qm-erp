<template>
  <div>
    <el-row :gutter="12" class="board" data-tour="pool-cards">
      <el-col v-for="p in board" :key="p.id" :xs="12" :sm="8" :md="6" :lg="4">
        <el-card shadow="hover" :class="['pool-card', p.abnormal_open > 0 ? 'danger' : '']">
          <div class="code">{{ p.code }} <el-tag size="small" :type="p.batch_no ? 'success' : 'info'">{{ p.batch_no ? '在用' : '空闲' }}</el-tag></div>
          <div class="meta">{{ p.zone || '-' }} · 容量 {{ p.capacity_kg }}kg</div>
          <div v-if="p.batch_no" class="batch">
            {{ p.batch_no }} · {{ p.batch_qty }}kg · {{ p.days_in_pool }}天
            <el-tag v-if="p.abnormal_open" type="danger" size="small">异常 {{ p.abnormal_open }}</el-tag>
            <el-tag v-if="p.alert_overdue_turn" type="warning" size="small">逾期未翻</el-tag>
            <el-tag v-if="p.alert_low_salt" type="warning" size="small">盐度低</el-tag>
            <el-tag v-if="p.alert_due_out" type="warning" size="small">到期未出</el-tag>
          </div>
          <el-button v-else size="small" type="primary" link @click="openCreate(p)">入池</el-button>
        </el-card>
      </el-col>
    </el-row>

    <el-card shadow="never">
      <div class="toolbar" data-tour="pool-actions">
        <el-select v-model="alert" placeholder="全部预警" clearable style="width: 140px" @change="loadBoard">
          <el-option label="逾期未翻池" value="overdue_turn" />
          <el-option label="盐度低于18" value="low_salt" />
          <el-option label="到期未出池" value="due_out" />
          <el-option label="未关闭异常" value="abnormal" />
        </el-select>
        <el-select v-model="query.status" placeholder="全部状态" clearable style="width: 130px">
          <el-option label="在池" value="在池" /><el-option label="已出池" value="已出池" /><el-option label="异常" value="异常" />
        </el-select>
        <el-input v-model="query.keyword" placeholder="池批次号" clearable style="width: 180px" @keyup.enter="load" />
        <el-button type="primary" @click="load">查询</el-button>
        <div class="spacer" />
        <el-button @click="exportBoard">导出看板</el-button>
        <el-button v-permission="'pools:edit'" type="primary" @click="openCreate()">鲜果入池</el-button>
      </div>
      <el-table :data="list" v-loading="loading" border data-tour="pool-table">
        <template #empty>
          <EmptyState
            illustration="pool"
            size="sm"
            title="暂无在池批次"
            description="鲜果入池后，池位占用和腌制天数会在这里更新"
            action-text="鲜果入池"
            @action="openCreate()"
          />
        </template>
        <el-table-column prop="serial_no" label="在池批次" width="150" />
        <el-table-column prop="pool_code" label="池位" width="90" />
        <el-table-column prop="status" label="状态" width="90" />
        <el-table-column prop="source_summary" label="鲜果来源" min-width="220" show-overflow-tooltip />
        <el-table-column prop="input_qty" label="入池量" width="100" align="right" />
        <el-table-column prop="remaining_qty" label="剩余" width="100" align="right" />
        <el-table-column prop="salt_ratio" label="盐比" width="80" align="right" />
        <el-table-column label="在池天数" width="90"><template #default="{ row }">{{ row.days_in_pool }} 天</template></el-table-column>
        <el-table-column label="异常" width="80"><template #default="{ row }"><el-tag v-if="row.open_abnormal" type="danger" size="small">{{ row.open_abnormal }}</el-tag><span v-else>-</span></template></el-table-column>
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="{ row }"><el-button size="small" @click="$router.push(`/production/pool/${row.id}`)">详情</el-button></template>
        </el-table-column>
      </el-table>
      <el-pagination class="pager" :current-page="page" :page-size="size" :total="total" layout="total, prev, pager, next" @current-change="(p) => { page = p; load() }" />
    </el-card>

    <el-dialog v-model="createVisible" title="鲜果入池" width="640px">
      <el-form label-width="100px">
        <el-form-item label="池位"><el-select v-model="form.pool_id" filterable style="width: 100%"><el-option v-for="p in pools" :key="p.id" :label="`${p.code}（${p.zone || '-'}）`" :value="p.id" /></el-select></el-form-item>
        <el-form-item label="鲜果批次">
          <div v-for="(s, i) in form.sources" :key="i" class="source-row">
            <el-select v-model="s.fresh_batch_id" filterable placeholder="选择鲜果批次" style="flex: 1">
              <el-option v-for="b in freshBatches" :key="b.id" :label="`${b.batch_no} ${b.material_name} 可用${b.available_qty}`" :value="b.id" />
            </el-select>
            <el-input-number v-model="s.qty" :min="0.01" :precision="2" placeholder="数量" />
            <el-button link type="danger" @click="form.sources.splice(i, 1)">删除</el-button>
          </div>
          <el-button link type="primary" @click="form.sources.push({ fresh_batch_id: null, qty: 0 })">+ 添加来源</el-button>
        </el-form-item>
        <el-row :gutter="12">
          <el-col :span="8"><el-form-item label="用盐量"><el-input-number v-model="form.salt_qty" :min="0" :precision="2" /></el-form-item></el-col>
          <el-col :span="8"><el-form-item label="盐比%"><el-input-number v-model="form.salt_ratio" :min="0" :max="100" :precision="2" /></el-form-item></el-col>
          <el-col :span="8"><el-form-item label="石灰量"><el-input-number v-model="form.lime_qty" :min="0" :precision="2" /></el-form-item></el-col>
        </el-row>
        <el-form-item label="预计出池"><el-date-picker v-model="form.expected_out_at" type="date" value-format="YYYY-MM-DD" style="width: 100%" /></el-form-item>
        <el-form-item label="备注"><el-input v-model="form.remark" type="textarea" /></el-form-item>
      </el-form>
      <template #footer><el-button @click="createVisible = false">取消</el-button><el-button type="primary" :loading="saving" @click="submitCreate">确认入池</el-button></template>
    </el-dialog>
  </div>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { getPoolBoard, getPoolBatchList, createPoolBatch, getPoolOptions, getInventoryBatchList } from '@/api'
import EmptyState from '@/components/EmptyState.vue'

const board = ref([])
const list = ref([])
const pools = ref([])
const freshBatches = ref([])
const loading = ref(false)
const saving = ref(false)
const createVisible = ref(false)
const page = ref(1)
const size = ref(20)
const total = ref(0)
const alert = ref('')
const query = reactive({ status: '', keyword: '' })
const form = reactive({ pool_id: null, sources: [{ fresh_batch_id: null, qty: 0 }], salt_qty: 0, salt_ratio: 0, lime_qty: 0, expected_out_at: '', remark: '' })

async function loadBoard() {
  const body = await getPoolBoard({ alert: alert.value })
  board.value = body.data || []
}
function exportBoard() {
  const head = ['池号', '池区', '状态', '在池批次', '在池量', '已渍天数', '异常数', '逾期未翻', '盐度低', '到期未出']
  const rows = board.value.map((p) => [p.code, p.zone, p.status, p.batch_no || '', p.batch_qty || 0, p.days_in_pool || 0, p.abnormal_open || 0, p.alert_overdue_turn ? '是' : '否', p.alert_low_salt ? '是' : '否', p.alert_due_out ? '是' : '否'])
  const csv = [head, ...rows].map((r) => r.map((x) => `"${String(x).replaceAll('"', '""')}"`).join(',')).join('\n')
  const blob = new Blob(['\ufeff' + csv], { type: 'text/csv;charset=utf-8' })
  const a = document.createElement('a')
  a.href = URL.createObjectURL(blob)
  a.download = '池位看板.csv'
  a.click()
  URL.revokeObjectURL(a.href)
}
async function load() {
  loading.value = true
  try {
    const body = await getPoolBatchList({ ...query, page: page.value, page_size: size.value })
    const res = body.data || {}
    list.value = res.list || []
    total.value = res.total || 0
  } finally { loading.value = false }
}
async function openCreate(pool) {
  form.pool_id = pool?.id || null
  form.sources = [{ fresh_batch_id: null, qty: 0 }]
  if (!pools.value.length) pools.value = await getPoolOptions({})
  const body = await getInventoryBatchList({ page: 1, page_size: 200, qc_status: '合格', stock_status: '正常' })
  const res = body.data || {}
  freshBatches.value = res.list || []
  createVisible.value = true
}
async function submitCreate() {
  if (!form.pool_id) return ElMessage.warning('请选择池位')
  const sources = form.sources.filter((s) => s.fresh_batch_id && s.qty > 0)
  if (!sources.length) return ElMessage.warning('请选择鲜果批次与数量')
  saving.value = true
  try {
    await createPoolBatch({ ...form, fresh_batch_ids: sources.map((s) => s.fresh_batch_id), qtys: sources.map((s) => s.qty) })
    ElMessage.success('入池成功')
    createVisible.value = false
    await Promise.all([loadBoard(), load()])
  } finally { saving.value = false }
}
onMounted(() => { loadBoard(); load() })
</script>

<style scoped>
.board { margin-bottom: 4px; }
.pool-card { margin-bottom: 12px; }
.pool-card.danger { border-color: var(--el-color-danger); }
.code { font-weight: 600; display: flex; justify-content: space-between; }
.meta { color: var(--el-text-color-secondary); font-size: 12px; margin: 6px 0; }
.batch { font-size: 12px; }
.toolbar { display: flex; gap: 8px; margin-bottom: 12px; }
.spacer { flex: 1; }
.source-row { display: flex; gap: 8px; width: 100%; margin-bottom: 8px; }
.pager { margin-top: 12px; justify-content: flex-end; }
</style>
