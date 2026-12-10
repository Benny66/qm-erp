<template>
  <div>
    <el-card shadow="never">
      <div class="toolbar">
        <el-input v-model="query.keyword" placeholder="模板编码 / 名称" clearable style="width: 200px" @keyup.enter="search" />
        <el-select v-model="query.line" placeholder="全部产线" clearable style="width: 160px">
          <el-option v-for="l in lines" :key="l" :label="l" :value="l" />
        </el-select>
        <el-select v-model="query.status" placeholder="全部状态" clearable style="width: 130px">
          <el-option v-for="s in statuses" :key="s" :label="s" :value="s" />
        </el-select>
        <el-button type="primary" @click="search">查询</el-button>
        <el-button @click="reset">重置</el-button>
        <div class="spacer" />
        <el-button v-permission="'process_templates:create'" type="primary" @click="openCreate">新增模板</el-button>
      </div>

      <el-table :data="list" v-loading="loading" border>
        <template #empty>
          <EmptyState
            illustration="master"
            size="sm"
            title="暂无工艺模板"
            description="新增模板后，生产工单会按工序生成"
          />
        </template>
        <el-table-column prop="code" label="模板编码" width="110" />
        <el-table-column prop="name" label="模板名称" min-width="180" show-overflow-tooltip />
        <el-table-column prop="line" label="产线" width="130" />
        <el-table-column prop="version" label="版本" width="80">
          <template #default="{ row }">v{{ row.version }}</template>
        </el-table-column>
        <el-table-column prop="step_count" label="工序数" width="90" />
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === '已生效' ? 'success' : row.status === '草稿' ? 'warning' : 'info'" size="small">
              {{ row.status }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="内置" width="80">
          <template #default="{ row }">
            <el-tag v-if="row.builtin" size="small">内置</el-tag>
            <span v-else>-</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="380" fixed="right">
          <template #default="{ row }">
            <el-button v-permission="'process_templates:view'" size="small" @click="openView(row)">查看</el-button>
            <el-button v-if="row.status === '草稿'" v-permission="'process_templates:edit'" size="small" @click="openEdit(row)">编辑</el-button>
            <el-button v-permission="'process_templates:create'" size="small" @click="handleVersion(row)">新版本</el-button>
            <el-button v-if="row.status === '草稿'" v-permission="'process_templates:edit'" size="small" type="primary" @click="handlePublish(row)">发布</el-button>
            <el-button v-if="row.status === '已生效'" v-permission="'process_templates:edit'" size="small" @click="handleDisable(row)">停用</el-button>
            <el-button v-if="row.status === '草稿' && !row.builtin" v-permission="'process_templates:delete'" size="small" type="danger" @click="handleDelete(row)">删除</el-button>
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

    <el-dialog v-model="dialogVisible" :title="dialogTitle" width="900px" top="6vh">
      <el-form :model="form" label-width="90px">
        <el-row :gutter="12">
          <el-col :span="10">
            <el-form-item label="模板名称" required><el-input v-model="form.name" :disabled="readonly" /></el-form-item>
          </el-col>
          <el-col :span="7">
            <el-form-item label="产线" required>
              <el-select v-model="form.line" :disabled="readonly" style="width: 100%">
                <el-option v-for="l in lines" :key="l" :label="l" :value="l" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="7">
            <el-form-item label="备注"><el-input v-model="form.remark" :disabled="readonly" /></el-form-item>
          </el-col>
        </el-row>

        <el-table :data="form.steps" border size="small">
          <el-table-column type="expand">
            <template #default="{ row }">
              <div class="params">
                <div class="params-head">
                  <span>工艺参数（上下限、是否必填）</span>
                  <el-button v-if="!readonly" size="small" @click="addParam(row)">添加参数</el-button>
                </div>
                <el-table :data="row.params" size="small" border>
                  <el-table-column label="参数名" width="160">
                    <template #default="{ row: p }"><el-input v-model="p.name" :disabled="readonly" /></template>
                  </el-table-column>
                  <el-table-column label="单位" width="90">
                    <template #default="{ row: p }"><el-input v-model="p.unit" :disabled="readonly" /></template>
                  </el-table-column>
                  <el-table-column label="下限" width="120">
                    <template #default="{ row: p }"><el-input-number v-model="p.min_value" :disabled="readonly" :precision="2" style="width: 100%" /></template>
                  </el-table-column>
                  <el-table-column label="上限" width="120">
                    <template #default="{ row: p }"><el-input-number v-model="p.max_value" :disabled="readonly" :precision="2" style="width: 100%" /></template>
                  </el-table-column>
                  <el-table-column label="必填" width="70">
                    <template #default="{ row: p }"><el-switch v-model="p.required" :disabled="readonly" /></template>
                  </el-table-column>
                  <el-table-column v-if="!readonly" label="操作" width="70">
                    <template #default="{ $index }">
                      <el-button size="small" type="danger" @click="row.params.splice($index, 1)">删</el-button>
                    </template>
                  </el-table-column>
                </el-table>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="工序号" width="90">
            <template #default="{ row }"><el-input-number v-model="row.seq" :min="1" :disabled="readonly" size="small" style="width: 100%" /></template>
          </el-table-column>
          <el-table-column label="工序名" min-width="160">
            <template #default="{ row }"><el-input v-model="row.name" :disabled="readonly" /></template>
          </el-table-column>
          <el-table-column label="关键工序" width="90">
            <template #default="{ row }"><el-switch v-model="row.key_step" :disabled="readonly" /></template>
          </el-table-column>
          <el-table-column label="触发质检" width="90">
            <template #default="{ row }"><el-switch v-model="row.trigger_qc" :disabled="readonly" /></template>
          </el-table-column>
          <el-table-column label="标准工时(h)" width="130">
            <template #default="{ row }"><el-input-number v-model="row.std_hours" :min="0" :precision="1" :disabled="readonly" style="width: 100%" /></template>
          </el-table-column>
          <el-table-column v-if="!readonly" label="操作" width="70">
            <template #default="{ $index }">
              <el-button size="small" type="danger" @click="form.steps.splice($index, 1)">删</el-button>
            </template>
          </el-table-column>
        </el-table>
        <el-button v-if="!readonly" class="add-row" @click="addStep">添加工序</el-button>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">关闭</el-button>
        <el-button v-if="!readonly" type="primary" :loading="submitting" @click="handleSave">保存草稿</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { computed, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { usePagedList } from '@/composables/usePagedList'
import {
  getProcessList, getProcessTemplate, createProcessTemplate, updateProcessTemplate,
  newProcessVersion, publishProcessTemplate, disableProcessTemplate, deleteProcessTemplate,
} from '@/api'
import EmptyState from '@/components/EmptyState.vue'

const lines = ['盐渍梅坯线', '凉果蜜饯线', '果酒线']
const statuses = ['草稿', '已生效', '已停用']

const { list, total, loading, query, page, pageSize, fetch, search, reset, handlePageChange, handleSizeChange } =
  usePagedList({
    fetcher: getProcessList,
    query: { keyword: '', line: '', status: '' },
  })

const dialogVisible = ref(false)
const readonly = ref(false)
const isEdit = ref(false)
const submitting = ref(false)
const dialogTitle = computed(() => (readonly.value ? '模板详情' : isEdit.value ? '编辑工序模板' : '新增工序模板'))

const emptyForm = () => ({ id: null, name: '', line: '盐渍梅坯线', remark: '', steps: [] })
const form = reactive(emptyForm())

function newStep(seq) {
  return { seq, name: '', key_step: false, trigger_qc: false, std_hours: 0, params: [] }
}

function openCreate() {
  readonly.value = false
  isEdit.value = false
  Object.assign(form, emptyForm())
  form.steps = [newStep(1)]
  dialogVisible.value = true
}

async function loadDetail(id) {
  const res = await getProcessTemplate(id)
  const d = res.data || {}
  Object.assign(form, {
    id: d.id,
    name: d.name,
    line: d.line,
    remark: d.remark || '',
    steps: (d.steps || []).filter((s) => s.seq).map((s) => ({
      seq: s.seq,
      name: s.name,
      key_step: s.key_step,
      trigger_qc: s.trigger_qc,
      std_hours: s.std_hours,
      params: (s.params || []).map((p) => ({
        name: p.name, unit: p.unit, min_value: p.min_value, max_value: p.max_value, required: p.required,
      })),
    })),
  })
}

async function openView(row) {
  await loadDetail(row.id)
  readonly.value = true
  dialogVisible.value = true
}

async function openEdit(row) {
  await loadDetail(row.id)
  readonly.value = false
  isEdit.value = true
  dialogVisible.value = true
}

function addStep() {
  form.steps.push(newStep(form.steps.length + 1))
}

function addParam(step) {
  step.params.push({ name: '', unit: '', min_value: 0, max_value: 0, required: false })
}

async function handleSave() {
  if (!form.name) return ElMessage.warning('请输入模板名称')
  if (!form.steps.length) return ElMessage.warning('至少需要一道工序')
  submitting.value = true
  try {
    const payload = { name: form.name, line: form.line, remark: form.remark, steps: form.steps }
    if (isEdit.value) {
      await updateProcessTemplate(form.id, payload)
      ElMessage.success('已保存')
    } else {
      await createProcessTemplate(payload)
      ElMessage.success('已创建草稿')
    }
    dialogVisible.value = false
    fetch()
  } finally {
    submitting.value = false
  }
}

function handleVersion(row) {
  ElMessageBox.confirm(`以「${row.name} v${row.version}」为蓝本复制一个新版本？`, '提示').then(async () => {
    await newProcessVersion(row.id)
    ElMessage.success('新版本已创建（草稿）')
    fetch()
  }).catch(() => {})
}

function handlePublish(row) {
  ElMessageBox.confirm('发布后同编码的旧版本会自动停用，确定？', '发布模板', { type: 'warning' })
    .then(async () => {
      await publishProcessTemplate(row.id)
      ElMessage.success('已发布')
      fetch()
    })
    .catch(() => {})
}

function handleDisable(row) {
  ElMessageBox.confirm('停用后该模板不再用于新生产批次，确定？', '提示', { type: 'warning' })
    .then(async () => {
      await disableProcessTemplate(row.id)
      ElMessage.success('已停用')
      fetch()
    })
    .catch(() => {})
}

function handleDelete(row) {
  ElMessageBox.confirm(`删除草稿模板「${row.name} v${row.version}」？`, '警告', { type: 'warning' })
    .then(async () => {
      await deleteProcessTemplate(row.id)
      ElMessage.success('已删除')
      fetch()
    })
    .catch(() => {})
}
</script>

<style scoped>
.toolbar { display: flex; align-items: center; gap: 8px; margin-bottom: 16px; flex-wrap: wrap; }
.spacer { flex: 1; }
.pager { margin-top: 16px; justify-content: flex-end; }
.add-row { margin-top: 8px; }
.params { padding: 8px 16px; background: #fafafa; }
.params-head { display: flex; justify-content: space-between; margin-bottom: 8px; color: #606266; }
</style>
