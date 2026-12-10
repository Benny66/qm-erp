<template>
  <div>
    <el-card shadow="never">
      <div class="toolbar" data-tour="batch-filters">
        <el-input v-model="query.keyword" placeholder="批次号 / 来源单号" clearable style="width: 200px" @keyup.enter="search" />
        <el-select v-model="query.material_id" placeholder="全部物料" clearable filterable style="width: 180px">
          <el-option v-for="m in materials" :key="m.id" :label="m.name" :value="m.id" />
        </el-select>
        <el-select v-model="query.warehouse_id" placeholder="全部仓库" clearable style="width: 140px">
          <el-option v-for="w in warehouses" :key="w.id" :label="w.name" :value="w.id" />
        </el-select>
        <el-select v-model="query.qc_status" placeholder="检验状态" clearable style="width: 120px">
          <el-option v-for="s in qcStatuses" :key="s" :label="s" :value="s" />
        </el-select>
        <el-select v-model="query.stock_status" placeholder="库存状态" clearable style="width: 120px">
          <el-option v-for="s in stockStatuses" :key="s" :label="s" :value="s" />
        </el-select>
        <el-select v-model="query.expiry" placeholder="效期分档" clearable style="width: 140px">
          <el-option label="30 天内到期" value="30" />
          <el-option label="60 天内到期" value="60" />
          <el-option label="90 天内到期" value="90" />
          <el-option label="已过期" value="expired" />
        </el-select>
        <el-button type="primary" @click="search">查询</el-button>
        <el-button @click="reset">重置</el-button>
        <div class="spacer" />
        <el-button v-permission="'inventory:export'" @click="handleExport">导出</el-button>
      </div>

      <el-table :data="list" v-loading="loading" border data-tour="batch-table">
        <template #empty>
          <EmptyState
            illustration="inventory"
            size="sm"
            title="暂无库存批次"
            description="完成入库后，批次、库位和效期会汇总到这里"
          />
        </template>
        <el-table-column prop="batch_no" label="批次号" width="150" />
        <el-table-column prop="material_name" label="物料" min-width="150" show-overflow-tooltip />
        <el-table-column prop="warehouse_name" label="仓库" width="110" />
        <el-table-column prop="location_code" label="库位" width="90" />
        <el-table-column prop="qty" label="数量" width="100" align="right" />
        <el-table-column prop="available_qty" label="可用量" width="100" align="right" />
        <el-table-column prop="qc_status" label="检验" width="90" />
        <el-table-column label="库存状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.stock_status === '正常' ? 'success' : row.stock_status === '冻结' ? 'danger' : 'warning'" size="small">
              {{ row.stock_status }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="source_type" label="来源" width="110" />
        <el-table-column label="库龄" width="80">
          <template #default="{ row }">{{ row.age_days }} 天</template>
        </el-table-column>
        <el-table-column label="剩余效期" width="100">
          <template #default="{ row }">
            <span v-if="row.days_to_expiry === null">-</span>
            <el-tag v-else :type="row.days_to_expiry < 0 ? 'danger' : row.days_to_expiry <= 30 ? 'warning' : 'info'" size="small">
              {{ row.days_to_expiry < 0 ? '已过期' : `${row.days_to_expiry} 天` }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="140" fixed="right">
          <template #default="{ row }">
            <el-button size="small" @click="openDetail(row)">详情</el-button>
            <el-button
              v-permission="'inventory:freeze'"
              size="small"
              :type="row.stock_status === '冻结' ? 'success' : 'danger'"
              @click="toggleFreeze(row)"
            >
              {{ row.stock_status === '冻结' ? '解冻' : '冻结' }}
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

    <el-drawer v-model="detailVisible" title="批次详情" size="560px">
      <template v-if="detail">
        <el-descriptions :column="2" border size="small">
          <el-descriptions-item label="批次号">{{ detail.batch.batch_no }}</el-descriptions-item>
          <el-descriptions-item label="状态">{{ detail.batch.stock_status }}</el-descriptions-item>
          <el-descriptions-item label="物料">{{ detail.batch.material_name }}</el-descriptions-item>
          <el-descriptions-item label="仓库/库位">{{ detail.batch.warehouse_name }} / {{ detail.batch.location_code || '-' }}</el-descriptions-item>
          <el-descriptions-item label="数量">{{ detail.batch.qty }}</el-descriptions-item>
          <el-descriptions-item label="可用量">{{ detail.batch.available_qty }}</el-descriptions-item>
          <el-descriptions-item label="检验">{{ detail.batch.qc_status }}</el-descriptions-item>
          <el-descriptions-item label="来源">{{ detail.batch.source_type }} {{ detail.batch.source_no }}</el-descriptions-item>
          <el-descriptions-item label="入库日期">{{ String(detail.batch.in_date).slice(0, 10) }}</el-descriptions-item>
          <el-descriptions-item label="库龄">{{ detail.batch.age_days }} 天</el-descriptions-item>
        </el-descriptions>
        <h4 class="sub-title">库存流水</h4>
        <el-table :data="detail.txns" border size="small" max-height="360">
          <el-table-column prop="occurred_at" label="时间" width="150">
            <template #default="{ row }">{{ String(row.occurred_at).replace('T', ' ').slice(0, 16) }}</template>
          </el-table-column>
          <el-table-column prop="txn_type" label="类型" width="100" />
          <el-table-column prop="qty" label="变动" width="90" align="right" />
          <el-table-column prop="after_qty" label="结存" width="90" align="right" />
          <el-table-column prop="doc_no" label="单据号" min-width="140" />
        </el-table>
        <h4 class="sub-title">质检与不合格处置</h4>
        <el-table :data="qcRecords.inspections" border size="small" max-height="240">
          <el-table-column prop="serial_no" label="检验单" width="150" />
          <el-table-column prop="inspection_type" label="类型" width="100" />
          <el-table-column prop="status" label="状态" width="90" />
          <el-table-column prop="conclusion" label="结论" width="90" />
          <el-table-column prop="created_at" label="发起时间" width="150">
            <template #default="{ row }">{{ String(row.created_at).replace('T', ' ').slice(0, 16) }}</template>
          </el-table-column>
        </el-table>
        <el-table :data="qcRecords.nonconformities" border size="small" max-height="240" style="margin-top: 8px">
          <el-table-column prop="serial_no" label="处置单" width="150" />
          <el-table-column prop="reason" label="原因" min-width="180" show-overflow-tooltip />
          <el-table-column prop="disposal" label="处置" width="100" />
          <el-table-column prop="status" label="状态" width="90" />
        </el-table>
      </template>
    </el-drawer>
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { usePagedList } from '@/composables/usePagedList'
import { saveResponseFile } from '@/utils/file'
import {
  getInventoryBatchList, getInventoryBatch, freezeInventoryBatch, exportInventoryBatches,
  getMaterialOptions, getWarehouseOptions, getBatchQcRecords,
} from '@/api'
import EmptyState from '@/components/EmptyState.vue'

const qcStatuses = ['待检', '合格', '不合格', '让步接收']
const stockStatuses = ['正常', '冻结', '待处理', '已报废']
const materials = ref([])
const warehouses = ref([])

const { list, total, loading, query, page, pageSize, fetch, search, reset, handlePageChange, handleSizeChange } =
  usePagedList({
    fetcher: getInventoryBatchList,
    query: { keyword: '', material_id: '', warehouse_id: '', qc_status: '', stock_status: '', expiry: '' },
  })

onMounted(async () => {
  const [m, w] = await Promise.all([getMaterialOptions(), getWarehouseOptions()])
  materials.value = Array.isArray(m?.data) ? m.data : m?.data?.list || []
  warehouses.value = Array.isArray(w?.data) ? w.data : w?.data?.list || []
  fetch()
})

const detailVisible = ref(false)
const detail = ref(null)
const qcRecords = ref({ inspections: [], nonconformities: [] })

async function openDetail(row) {
  const [res, qc] = await Promise.all([getInventoryBatch(row.id), getBatchQcRecords(row.id)])
  detail.value = res.data
  qcRecords.value = qc.data || { inspections: [], nonconformities: [] }
  detailVisible.value = true
}

function toggleFreeze(row) {
  const freeze = row.stock_status !== '冻结'
  const run = async (reason = '') => {
    await freezeInventoryBatch(row.id, { freeze, reason })
    ElMessage.success(freeze ? '已冻结' : '已解冻')
    detailVisible.value = false
    fetch()
  }
  if (!freeze) return run()
  ElMessageBox.prompt('冻结后该批次不可出库，请填写原因。', `冻结 ${row.batch_no}`, {
    inputPlaceholder: '冻结原因',
    inputValidator: (v) => (v ? true : '请填写原因'),
    type: 'warning',
  }).then(({ value }) => run(value)).catch(() => {})
}

async function handleExport() {
  const res = await exportInventoryBatches({
    keyword: query.keyword || undefined,
    material_id: query.material_id || undefined,
    warehouse_id: query.warehouse_id || undefined,
    qc_status: query.qc_status || undefined,
    stock_status: query.stock_status || undefined,
    expiry: query.expiry || undefined,
  })
  saveResponseFile(res, '库存批次台账.xlsx')
}
</script>

<style scoped>
.toolbar { display: flex; align-items: center; gap: 8px; margin-bottom: 16px; flex-wrap: wrap; }
.spacer { flex: 1; }
.pager { margin-top: 16px; justify-content: flex-end; }
.sub-title { margin: 18px 0 8px; font-size: 14px; color: #606266; }
</style>
