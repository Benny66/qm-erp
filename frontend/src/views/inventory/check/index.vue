<template>
  <div>
    <el-card shadow="never">
      <div class="toolbar">
        <el-select v-model="query.warehouse_id" placeholder="全部仓库" clearable style="width: 160px">
          <el-option v-for="w in warehouses" :key="w.id" :label="w.name" :value="w.id" />
        </el-select>
        <el-select v-model="query.status" placeholder="全部状态" clearable style="width: 130px">
          <el-option label="草稿" value="草稿" />
          <el-option label="已审核" value="已审核" />
        </el-select>
        <el-button type="primary" @click="search">查询</el-button>
        <el-button @click="reset">重置</el-button>
        <div class="spacer" />
        <el-button v-permission="'inventory:import'" @click="downloadTemplate">期初模板</el-button>
        <el-upload
          v-permission="'inventory:import'"
          :show-file-list="false"
          :http-request="handleImport"
          accept=".xlsx"
          style="display: inline-block; margin: 0 8px"
        >
          <el-button>期初导入</el-button>
        </el-upload>
        <el-button v-permission="'inventory:check'" type="primary" @click="createVisible = true">新建盘点</el-button>
      </div>

      <el-table :data="list" v-loading="loading" border>
        <el-table-column prop="serial_no" label="盘点单号" width="170" />
        <el-table-column label="仓库" width="140">
          <template #default="{ row }">{{ warehouseName(row.warehouse_id) }}</template>
        </el-table-column>
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === '已审核' ? 'success' : 'info'" size="small">{{ row.status }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="创建时间" width="160">
          <template #default="{ row }">{{ String(row.created_at).replace('T', ' ').slice(0, 16) }}</template>
        </el-table-column>
        <el-table-column prop="remark" label="备注" min-width="160" />
        <el-table-column label="操作" width="160" fixed="right">
          <template #default="{ row }">
            <el-button size="small" @click="openDetail(row)">{{ row.status === '草稿' ? '录入/审核' : '查看' }}</el-button>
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

    <el-dialog v-model="createVisible" title="新建盘点单" width="420px">
      <el-form label-width="90px">
        <el-form-item label="盘点仓库" required>
          <el-select v-model="createForm.warehouse_id" style="width: 100%">
            <el-option v-for="w in warehouses" :key="w.id" :label="w.name" :value="w.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="createForm.remark" type="textarea" :rows="2" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="createVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="submitCreate">生成盘点单</el-button>
      </template>
    </el-dialog>

    <el-drawer v-model="detailVisible" :title="`盘点单 ${check?.serial_no || ''}`" size="640px">
      <template v-if="check">
        <el-descriptions :column="3" border size="small">
          <el-descriptions-item label="仓库">{{ warehouseName(check.warehouse_id) }}</el-descriptions-item>
          <el-descriptions-item label="状态">{{ check.status }}</el-descriptions-item>
          <el-descriptions-item label="备注">{{ check.remark || '-' }}</el-descriptions-item>
        </el-descriptions>

        <el-table :data="items" border size="small" class="items">
          <el-table-column prop="batch_no" label="批次号" width="140" />
          <el-table-column prop="book_qty" label="账面" width="90" align="right" />
          <el-table-column label="实盘" width="130">
            <template #default="{ row }">
              <el-input-number
                v-model="row.actual_qty"
                :min="0"
                :precision="2"
                :disabled="check.status !== '草稿'"
                size="small"
                style="width: 110px"
                @change="(v) => onActualChange(row, v)"
              />
            </template>
          </el-table-column>
          <el-table-column prop="diff_qty" label="差异" width="90" align="right" />
          <el-table-column label="差异原因" min-width="150">
            <template #default="{ row }">
              <el-input
                v-model="row.diff_reason"
                size="small"
                :disabled="check.status !== '草稿'"
                placeholder="有差异必填"
              />
            </template>
          </el-table-column>
        </el-table>

        <div v-if="check.status === '草稿'" class="drawer-actions">
          <el-button v-permission="'inventory:check'" :loading="submitting" @click="submitSave">保存实盘</el-button>
          <el-button v-permission="'inventory:check'" type="primary" :loading="submitting" @click="submitApprove">
            审核并调整库存
          </el-button>
        </div>
      </template>
    </el-drawer>
  </div>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { usePagedList } from '@/composables/usePagedList'
import { saveResponseFile, toUploadFormData } from '@/utils/file'
import {
  getInventoryCheckList, getInventoryCheck, createInventoryCheck, saveInventoryCheck,
  approveInventoryCheck, getWarehouseOptions, getInitialBatchTemplate, importInitialBatches,
} from '@/api'

const warehouses = ref([])
const { list, total, loading, query, page, pageSize, fetch, search, reset, handlePageChange, handleSizeChange } =
  usePagedList({
    fetcher: getInventoryCheckList,
    query: { warehouse_id: '', status: '' },
  })

onMounted(async () => {
  const res = await getWarehouseOptions()
  warehouses.value = Array.isArray(res?.data) ? res.data : res?.data?.list || []
  fetch()
})

function warehouseName(id) {
  return warehouses.value.find((w) => w.id === id)?.name || '-'
}

const createVisible = ref(false)
const createForm = reactive({ warehouse_id: null, remark: '' })
const submitting = ref(false)

async function submitCreate() {
  if (!createForm.warehouse_id) return ElMessage.warning('请选择盘点仓库')
  submitting.value = true
  try {
    await createInventoryCheck({ ...createForm })
    ElMessage.success('盘点单已生成')
    createVisible.value = false
    fetch()
  } catch (e) {
    // 拦截器提示
  } finally {
    submitting.value = false
  }
}

const detailVisible = ref(false)
const check = ref(null)
const items = ref([])

async function openDetail(row) {
  const res = await getInventoryCheck(row.id)
  check.value = res.data.check
  items.value = res.data.items || []
  detailVisible.value = true
}

function onActualChange(row, v) {
  row.diff_qty = Number(((Number(v) || 0) - Number(row.book_qty || 0)).toFixed(2))
}

function buildItems() {
  return items.value.map((it) => ({ id: it.id, actual_qty: Number(it.actual_qty || 0), diff_reason: it.diff_reason }))
}

async function submitSave() {
  const bad = items.value.find((it) => Number(it.diff_qty) !== 0 && !it.diff_reason)
  if (bad) return ElMessage.warning(`批次 ${bad.batch_no} 有差异，请填写原因`)
  submitting.value = true
  try {
    await saveInventoryCheck(check.value.id, { items: buildItems() })
    ElMessage.success('实盘已保存')
    detailVisible.value = false
    fetch()
  } finally {
    submitting.value = false
  }
}

function submitApprove() {
  ElMessageBox.confirm('审核后将按差异生成调整流水并更新批次余额，且不可撤销。', '确认审核', { type: 'warning' })
    .then(async () => {
      submitting.value = true
      try {
        await saveInventoryCheck(check.value.id, { items: buildItems() })
        await approveInventoryCheck(check.value.id)
        ElMessage.success('审核完成，库存已调整')
        detailVisible.value = false
        fetch()
      } finally {
        submitting.value = false
      }
    })
    .catch(() => {})
}

async function downloadTemplate() {
  const res = await getInitialBatchTemplate()
  saveResponseFile(res, '期初库存导入模板.xlsx')
}

async function handleImport(option) {
  try {
    const res = await importInitialBatches(toUploadFormData(option.file))
    ElMessage.success(`导入成功：${res.data.count} 条`)
    fetch()
  } catch (e) {
    // 逐行错误由拦截器提示
  }
}
</script>

<style scoped>
.toolbar { display: flex; align-items: center; gap: 8px; margin-bottom: 16px; flex-wrap: wrap; }
.spacer { flex: 1; }
.pager { margin-top: 16px; justify-content: flex-end; }
.items { margin-top: 14px; }
.drawer-actions { margin-top: 16px; display: flex; gap: 8px; }
</style>
