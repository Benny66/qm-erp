<template>
  <div>
    <el-card shadow="never">
      <div class="toolbar">
        <el-input v-model="query.keyword" placeholder="编码 / 名称 / 地址" clearable style="width: 220px" @keyup.enter="search" />
        <el-select v-model="query.type" placeholder="全部类型" clearable style="width: 170px">
          <el-option v-for="t in types" :key="t" :label="t" :value="t" />
        </el-select>
        <el-button type="primary" @click="search">查询</el-button>
        <el-button @click="reset">重置</el-button>
        <div class="spacer" />
        <el-button v-permission="'warehouses:create'" type="primary" @click="openCreate">新增仓库</el-button>
      </div>

      <el-table :data="list" v-loading="loading" border>
        <template #empty>
          <EmptyState
            illustration="master"
            size="sm"
            title="暂无仓库档案"
            description="新增仓库后，入库和库存查询会按仓汇总"
          />
        </template>
        <el-table-column prop="code" label="编码" width="100" />
        <el-table-column prop="name" label="仓库名称" min-width="160" />
        <el-table-column prop="type" label="类型" width="150" />
        <el-table-column prop="address" label="地址" min-width="200" show-overflow-tooltip />
        <el-table-column label="库位管理" width="100">
          <template #default="{ row }">
            <el-tag :type="row.location_managed ? 'success' : 'info'" size="small">{{ row.location_managed ? '启用' : '未启用' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'info'" size="small">{{ row.status === 1 ? '启用' : '停用' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="250" fixed="right">
          <template #default="{ row }">
            <el-button v-permission="'warehouses:edit'" size="small" @click="openLocations(row)">库位</el-button>
            <el-button v-permission="'warehouses:edit'" size="small" @click="openEdit(row)">编辑</el-button>
            <el-button v-permission="'warehouses:delete'" size="small" type="danger" @click="handleDelete(row)">删除</el-button>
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

    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑仓库' : '新增仓库'" width="560px">
      <el-form :model="form" label-width="100px">
        <el-form-item label="仓库名称" required><el-input v-model="form.name" /></el-form-item>
        <el-form-item label="仓库类型" required>
          <el-select v-model="form.type" style="width: 100%">
            <el-option v-for="t in types" :key="t" :label="t" :value="t" />
          </el-select>
        </el-form-item>
        <el-form-item label="地址"><el-input v-model="form.address" /></el-form-item>
        <el-form-item label="启用库位">
          <el-switch v-model="form.location_managed" />
        </el-form-item>
        <el-form-item label="状态">
          <el-switch v-model="form.status" :active-value="1" :inactive-value="0" />
        </el-form-item>
        <el-form-item label="备注"><el-input v-model="form.remark" type="textarea" :rows="2" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>

    <el-drawer v-model="locationVisible" :title="`库位管理 - ${currentWarehouse?.name || ''}`" size="480px">
      <div v-if="!currentWarehouse?.location_managed" class="tip">
        该仓库未启用库位管理，请在编辑里打开「启用库位」。
      </div>
      <template v-else>
        <div class="toolbar">
          <el-input v-model="locationCode" placeholder="库位编码，如 A01" style="width: 200px" />
          <el-input v-model="locationName" placeholder="库位名称（可空）" style="width: 200px" />
          <el-button v-permission="'warehouses:edit'" type="primary" @click="addLocation">添加</el-button>
        </div>
        <el-table :data="locations" border>
          <el-table-column prop="code" label="编码" width="120" />
          <el-table-column prop="name" label="名称" />
          <el-table-column label="操作" width="90">
            <template #default="{ row }">
              <el-button v-permission="'warehouses:edit'" data-demo-delete="true" size="small" type="danger" @click="removeLocation(row)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </template>
    </el-drawer>
  </div>
</template>

<script setup>
import { reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { usePagedList } from '@/composables/usePagedList'
import {
  getWarehouseList, createWarehouse, updateWarehouse, deleteWarehouse,
  getWarehouseLocations, createWarehouseLocation, deleteWarehouseLocation,
} from '@/api'
import EmptyState from '@/components/EmptyState.vue'

const types = ['原料库', '辅料包材库', '梅坯库', '成品库', '待检区', '不合格品隔离区', '晒场']

const { list, total, loading, query, page, pageSize, fetch, search, reset, handlePageChange, handleSizeChange } =
  usePagedList({
    fetcher: getWarehouseList,
    query: { keyword: '', type: '' },
  })

const dialogVisible = ref(false)
const isEdit = ref(false)
const submitting = ref(false)
const emptyForm = () => ({ id: null, name: '', type: '原料库', address: '', location_managed: true, status: 1, remark: '' })
const form = reactive(emptyForm())

const locationVisible = ref(false)
const currentWarehouse = ref(null)
const locations = ref([])
const locationCode = ref('')
const locationName = ref('')

function openCreate() {
  isEdit.value = false
  Object.assign(form, emptyForm())
  dialogVisible.value = true
}

function openEdit(row) {
  isEdit.value = true
  Object.assign(form, emptyForm(), row)
  dialogVisible.value = true
}

async function handleSubmit() {
  if (!form.name) return ElMessage.warning('请输入仓库名称')
  submitting.value = true
  try {
    if (isEdit.value) {
      await updateWarehouse(form.id, form)
      ElMessage.success('更新成功')
    } else {
      await createWarehouse(form)
      ElMessage.success('创建成功')
    }
    dialogVisible.value = false
    fetch()
  } finally {
    submitting.value = false
  }
}

function handleDelete(row) {
  ElMessageBox.confirm(`确定删除仓库「${row.name}」？有库位或库存时会被拒绝。`, '警告', { type: 'warning' })
    .then(async () => {
      await deleteWarehouse(row.id)
      ElMessage.success('删除成功')
      fetch()
    })
    .catch(() => {})
}

async function openLocations(row) {
  currentWarehouse.value = row
  locationVisible.value = true
  await loadLocations()
}

async function loadLocations() {
  if (!currentWarehouse.value) return
  const res = await getWarehouseLocations({ warehouse_id: currentWarehouse.value.id })
  locations.value = res.data || []
}

async function addLocation() {
  if (!locationCode.value) return ElMessage.warning('请输入库位编码')
  await createWarehouseLocation({
    warehouse_id: currentWarehouse.value.id,
    code: locationCode.value,
    name: locationName.value || locationCode.value,
    status: 1,
  })
  ElMessage.success('已添加')
  locationCode.value = ''
  locationName.value = ''
  loadLocations()
}

function removeLocation(row) {
  ElMessageBox.confirm(`删除库位「${row.code}」？有库存时会被拒绝。`, '警告', { type: 'warning' })
    .then(async () => {
      await deleteWarehouseLocation(row.id)
      ElMessage.success('已删除')
      loadLocations()
    })
    .catch(() => {})
}
</script>

<style scoped>
.toolbar { display: flex; align-items: center; gap: 8px; margin-bottom: 16px; flex-wrap: wrap; }
.spacer { flex: 1; }
.pager { margin-top: 16px; justify-content: flex-end; }
.tip { color: #909399; padding: 12px 0; }
</style>
