<template>
  <div>
    <el-row :gutter="12" class="stats">
      <el-col v-for="s in stats" :key="s.workshop" :span="6">
        <el-card shadow="never">
          <div class="stat-title">{{ s.workshop }}</div>
          <div class="stat-main">{{ s.occupied }} / {{ s.total }} 池在用</div>
          <div class="stat-sub">空闲 {{ s.idle }} · 异常 {{ s.abnormal }} · 清洗 {{ s.clean }}</div>
        </el-card>
      </el-col>
    </el-row>

    <el-card shadow="never">
      <div class="toolbar">
        <el-input v-model="query.keyword" placeholder="池号 / 当前批次" clearable style="width: 200px" @keyup.enter="search" />
        <el-select v-model="query.workshop" placeholder="全部车间" clearable style="width: 150px">
          <el-option v-for="w in workshops" :key="w" :label="w" :value="w" />
        </el-select>
        <el-select v-model="query.status" placeholder="全部状态" clearable style="width: 130px">
          <el-option v-for="s in statuses" :key="s" :label="s" :value="s" />
        </el-select>
        <el-button type="primary" @click="search">查询</el-button>
        <el-button @click="reset">重置</el-button>
        <div class="spacer" />
        <el-button v-permission="'pools:create'" type="primary" @click="openCreate">新增腌制池</el-button>
        <el-button v-permission="'pools:create'" @click="handleDownloadTemplate">导入模板</el-button>
        <el-upload
          v-permission="'pools:create'"
          :show-file-list="false"
          :http-request="handleImport"
          accept=".xlsx"
          style="display: inline-block"
        >
          <el-button>导入</el-button>
        </el-upload>
      </div>

      <el-table :data="list" v-loading="loading" border>
        <template #empty>
          <EmptyState
            illustration="master"
            size="sm"
            title="暂无池位档案"
            description="新增池位后，鲜果入池可以直接选择池号"
          />
        </template>
        <el-table-column prop="code" label="池号" width="120" />
        <el-table-column prop="zone" label="池区" width="70" />
        <el-table-column prop="location_code" label="库位" width="70" />
        <el-table-column prop="container_type" label="容器类型" width="110" />
        <el-table-column prop="workshop" label="车间" width="130" />
        <el-table-column label="容量 / 存量" width="150">
          <template #default="{ row }">{{ row.capacity_kg }} / {{ row.current_qty_kg }} kg</template>
        </el-table-column>
        <el-table-column prop="current_pool_batch" label="当前批次" width="140" />
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="poolTag(row.status)" size="small">{{ row.status }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="120" fixed="right">
          <template #default="{ row }">
            <el-button v-permission="'pools:edit'" size="small" @click="openEdit(row)">编辑</el-button>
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

    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑腌制池' : '新增腌制池'" width="560px">
      <el-form :model="form" label-width="110px">
        <el-form-item v-if="isEdit" label="池号"><el-input v-model="form.code" disabled /></el-form-item>
        <el-row :gutter="12">
          <el-col :span="12">
            <el-form-item label="池区" required><el-input v-model="form.zone" maxlength="1" placeholder="1 位字母，如 A" /></el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="库位编号" required><el-input v-model="form.location_code" maxlength="2" placeholder="2 位，如 01" /></el-form-item>
          </el-col>
        </el-row>
        <el-form-item label="容器类型" required>
          <el-select v-model="form.container_type" style="width: 100%">
            <el-option label="水泥池" value="水泥池" />
            <el-option label="大瓦缸" value="大瓦缸" />
            <el-option label="不锈钢罐" value="不锈钢罐" />
          </el-select>
        </el-form-item>
        <el-form-item label="所属车间" required><el-input v-model="form.workshop" /></el-form-item>
        <el-form-item label="容量(kg)" required><el-input-number v-model="form.capacity_kg" :min="1" style="width: 100%" /></el-form-item>
        <el-form-item label="状态" required>
          <el-select v-model="form.status" style="width: 100%">
            <el-option v-for="s in statuses" :key="s" :label="s" :value="s" />
          </el-select>
        </el-form-item>
        <el-form-item label="备注"><el-input v-model="form.remark" type="textarea" :rows="2" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { usePagedList } from '@/composables/usePagedList'
import { saveResponseFile, toUploadFormData } from '@/utils/file'
import { getPoolList, createPool, updatePool, getPoolStats, getPoolTemplate, importPools } from '@/api'
import EmptyState from '@/components/EmptyState.vue'

const statuses = ['空闲', '已占用', '异常', '待清洗', '清洗中', '维修', '停用']
const workshops = ['盐渍一车间', '盐渍二车间', '凉果车间', '果酒车间']

const stats = ref([])
const dialogVisible = ref(false)
const isEdit = ref(false)
const submitting = ref(false)

const emptyForm = () => ({
  id: null, code: '', zone: '', location_code: '', container_type: '水泥池',
  workshop: '盐渍一车间', capacity_kg: 1000, current_qty_kg: 0, status: '空闲', remark: '',
})
const form = reactive(emptyForm())

const { list, total, loading, query, page, pageSize, fetch, search, reset, handlePageChange, handleSizeChange } =
  usePagedList({
    fetcher: getPoolList,
    query: { keyword: '', workshop: '', status: '' },
  })

function poolTag(s) {
  return { 空闲: 'success', 已占用: 'warning', 异常: 'danger', 停用: 'info' }[s] || 'info'
}

async function loadStats() {
  const res = await getPoolStats()
  stats.value = res.data || []
}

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
  if (!form.zone || !form.location_code) return ElMessage.warning('请填写池区与库位编号')
  if (!form.workshop) return ElMessage.warning('请填写所属车间')
  submitting.value = true
  try {
    if (isEdit.value) {
      await updatePool(form.id, form)
      ElMessage.success('更新成功')
    } else {
      await createPool(form)
      ElMessage.success('创建成功')
    }
    dialogVisible.value = false
    fetch()
    loadStats()
  } finally {
    submitting.value = false
  }
}

async function handleDownloadTemplate() {
  const res = await getPoolTemplate()
  saveResponseFile(res, '腌制池导入模板.xlsx')
}

async function handleImport(option) {
  try {
    const res = await importPools(toUploadFormData(option.file))
    ElMessage.success(`导入成功：${res.data.count} 个池`)
    fetch()
    loadStats()
  } catch (e) {
    // 逐行错误由拦截器提示
  }
}

loadStats()
</script>

<style scoped>
.stats { margin-bottom: 12px; }
.stat-title { color: #606266; font-size: 13px; }
.stat-main { font-size: 20px; font-weight: 600; margin: 6px 0; }
.stat-sub { color: #909399; font-size: 12px; }
.toolbar { display: flex; align-items: center; gap: 8px; margin-bottom: 16px; flex-wrap: wrap; }
.spacer { flex: 1; }
.pager { margin-top: 16px; justify-content: flex-end; }
</style>
