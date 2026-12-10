<template>
  <div>
    <el-card shadow="never" class="block">
      <template #header>
        <div class="card-head">
          <span>历史批次映射</span>
          <div>
            <el-button v-permission="'batch_mappings:create'" @click="handleTemplate">导入模板</el-button>
            <el-upload
              v-permission="'batch_mappings:create'"
              :show-file-list="false"
              :http-request="handleImport"
              accept=".xlsx"
              style="display: inline-block; margin: 0 8px"
            >
              <el-button type="primary">导入映射</el-button>
            </el-upload>
            <el-button v-permission="'batch_mappings:create'" @click="openCreate">手工新增</el-button>
          </div>
        </div>
      </template>

      <div class="toolbar">
        <el-input v-model="query.keyword" placeholder="旧批次号 / 新批次号" clearable style="width: 220px" @keyup.enter="search" />
        <el-button type="primary" @click="search">查询</el-button>
        <el-button @click="reset">重置</el-button>
        <div class="spacer" />
        <el-input v-model="lookupOld" placeholder="按旧批次号查新号" style="width: 220px" />
        <el-button @click="doResolve">追溯查询</el-button>
        <span v-if="lookupResult" class="lookup">
          旧号 {{ lookupResult.old_batch_no }} → 新号 <b>{{ lookupResult.new_batch_no }}</b>（{{ lookupResult.qty }} kg）
        </span>
      </div>

      <el-table :data="list" v-loading="loading" border>
        <el-table-column prop="old_batch_no" label="旧批次号" width="170" />
        <el-table-column prop="new_batch_no" label="新批次号" width="170" />
        <el-table-column prop="material_id" label="物料ID" width="90" />
        <el-table-column prop="qty" label="数量(kg)" width="110" />
        <el-table-column label="生产日期" width="120">
          <template #default="{ row }">{{ (row.production_date || '').slice(0, 10) || '-' }}</template>
        </el-table-column>
        <el-table-column label="有效期至" width="120">
          <template #default="{ row }">{{ (row.expiry_date || '').slice(0, 10) || '-' }}</template>
        </el-table-column>
        <el-table-column prop="source" label="来源" width="110" />
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="{ row }">
            <el-button v-permission="'batch_mappings:create'" size="small" @click="openEdit(row)">编辑</el-button>
            <el-button v-permission="'batch_mappings:create'" data-demo-delete="true" size="small" type="danger" @click="handleDelete(row)">删除</el-button>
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

    <el-card shadow="never" class="block">
      <template #header>
        <div class="card-head">
          <span>期初库存导入（历史批次，导入后不可改数量）</span>
          <div>
            <el-button v-permission="'inventory:import'" @click="handleInitialTemplate">期初模板</el-button>
            <el-upload
              v-permission="'inventory:import'"
              :show-file-list="false"
              :http-request="handleInitialImport"
              accept=".xlsx"
              style="display: inline-block; margin-left: 8px"
            >
              <el-button type="primary">导入期初</el-button>
            </el-upload>
          </div>
        </div>
      </template>
      <div class="tip">
        模板列：物料编码、仓库编码、库位编码、数量、生产日期、有效期至、旧批次号。填了旧批次号会自动建立「旧号 → 新号」映射。
      </div>
    </el-card>

    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑映射' : '新增映射'" width="560px">
      <el-form :model="form" label-width="100px">
        <el-form-item label="旧批次号" required><el-input v-model="form.old_batch_no" /></el-form-item>
        <el-form-item label="新批次号" required><el-input v-model="form.new_batch_no" /></el-form-item>
        <el-form-item label="物料" required>
          <LookupSelect v-model="form.material_id" :load="loadMaterials" placeholder="请选择物料" />
        </el-form-item>
        <el-form-item label="数量(kg)"><el-input-number v-model="form.qty" :min="0" :precision="2" style="width: 100%" /></el-form-item>
        <el-form-item label="生产日期">
          <el-date-picker v-model="form.production_date" type="date" value-format="YYYY-MM-DD" style="width: 100%" />
        </el-form-item>
        <el-form-item label="有效期至">
          <el-date-picker v-model="form.expiry_date" type="date" value-format="YYYY-MM-DD" style="width: 100%" />
        </el-form-item>
        <el-form-item label="来源"><el-input v-model="form.source" placeholder="期初导入 / 系统迁移" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="handleSave">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import LookupSelect from '@/components/LookupSelect.vue'
import { usePagedList } from '@/composables/usePagedList'
import { saveResponseFile, toUploadFormData } from '@/utils/file'
import {
  getBatchMappingList, createBatchMapping, updateBatchMapping, deleteBatchMapping, resolveBatchMapping,
  getBatchMappingTemplate, importBatchMappings, getInitialBatchTemplate, importInitialBatches, getMaterialOptions,
} from '@/api'

const { list, total, loading, query, page, pageSize, fetch, search, reset, handlePageChange, handleSizeChange } =
  usePagedList({
    fetcher: getBatchMappingList,
    query: { keyword: '' },
  })

const lookupOld = ref('')
const lookupResult = ref(null)

const dialogVisible = ref(false)
const isEdit = ref(false)
const submitting = ref(false)
const emptyForm = () => ({
  id: null, old_batch_no: '', new_batch_no: '', material_id: null, qty: 0,
  production_date: '', expiry_date: '', source: '期初导入',
})
const form = reactive(emptyForm())

function loadMaterials() {
  return getMaterialOptions()
}

async function doResolve() {
  if (!lookupOld.value) return ElMessage.warning('请输入旧批次号')
  try {
    const res = await resolveBatchMapping({ old_batch_no: lookupOld.value })
    lookupResult.value = res.data
  } catch (e) {
    lookupResult.value = null
  }
}

function openCreate() {
  isEdit.value = false
  Object.assign(form, emptyForm())
  dialogVisible.value = true
}

function openEdit(row) {
  isEdit.value = true
  Object.assign(form, emptyForm(), row, {
    production_date: (row.production_date || '').slice(0, 10),
    expiry_date: (row.expiry_date || '').slice(0, 10),
  })
  dialogVisible.value = true
}

async function handleSave() {
  if (!form.old_batch_no || !form.new_batch_no) return ElMessage.warning('旧批次号与新批次号都不能为空')
  if (!form.material_id) return ElMessage.warning('请选择物料')
  submitting.value = true
  try {
    const payload = {
      ...form,
      production_date: form.production_date ? `${form.production_date}T00:00:00+08:00` : null,
      expiry_date: form.expiry_date ? `${form.expiry_date}T00:00:00+08:00` : null,
    }
    if (isEdit.value) {
      await updateBatchMapping(form.id, payload)
      ElMessage.success('已更新')
    } else {
      await createBatchMapping(payload)
      ElMessage.success('已创建')
    }
    dialogVisible.value = false
    fetch()
  } finally {
    submitting.value = false
  }
}

function handleDelete(row) {
  ElMessageBox.confirm(`删除映射「${row.old_batch_no} → ${row.new_batch_no}」？`, '警告', { type: 'warning' })
    .then(async () => {
      await deleteBatchMapping(row.id)
      ElMessage.success('已删除')
      fetch()
    })
    .catch(() => {})
}

async function handleTemplate() {
  const res = await getBatchMappingTemplate()
  saveResponseFile(res, '历史批次映射导入模板.xlsx')
}

async function handleImport(option) {
  try {
    const res = await importBatchMappings(toUploadFormData(option.file))
    ElMessage.success(`导入成功：${res.data.count} 条`)
    fetch()
  } catch (e) {
    // 逐行错误由拦截器提示
  }
}

async function handleInitialTemplate() {
  const res = await getInitialBatchTemplate()
  saveResponseFile(res, '期初库存导入模板.xlsx')
}

async function handleInitialImport(option) {
  try {
    const res = await importInitialBatches(toUploadFormData(option.file))
    ElMessage.success(`期初导入成功：${res.data.count} 个批次`)
    fetch()
  } catch (e) {
    // 逐行错误由拦截器提示
  }
}
</script>

<style scoped>
.block { margin-bottom: 12px; }
.card-head { display: flex; justify-content: space-between; align-items: center; }
.toolbar { display: flex; align-items: center; gap: 8px; margin-bottom: 16px; flex-wrap: wrap; }
.spacer { flex: 1; }
.pager { margin-top: 16px; justify-content: flex-end; }
.lookup { color: #303133; }
.tip { color: #909399; font-size: 13px; }
</style>
