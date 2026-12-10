<template>
  <div>
    <el-card shadow="never">
      <div class="toolbar">
        <el-input v-model="query.keyword" placeholder="单号 / 备注" clearable style="width: 200px" @keyup.enter="search" />
        <el-select v-model="query.status" placeholder="全部状态" clearable style="width: 130px">
          <el-option v-for="s in statuses" :key="s" :label="s" :value="s" />
        </el-select>
        <el-button type="primary" @click="search">查询</el-button>
        <el-button @click="reset">重置</el-button>
        <div class="spacer" />
        <el-button v-permission="'purchase_prices:create'" type="primary" @click="openCreate">新增价格表</el-button>
      </div>

      <el-table :data="list" v-loading="loading" border>
        <template #empty>
          <EmptyState
            illustration="master"
            size="sm"
            title="暂无价格表"
            description="新增价格表后，收购开单会按生效日期取价"
          />
        </template>
        <el-table-column prop="code" label="价格表号" width="120" />
        <el-table-column label="生效日期" width="120">
          <template #default="{ row }">{{ formatDate(row.effective_date) }}</template>
        </el-table-column>
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="statusTag(row.status)" size="small">{{ row.status }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="remark" label="备注" min-width="180" show-overflow-tooltip />
        <el-table-column label="操作" width="330" fixed="right">
          <template #default="{ row }">
            <el-button v-permission="'purchase_prices:view'" size="small" @click="openDetail(row)">查看</el-button>
            <el-button v-if="row.status === '草稿'" v-permission="'purchase_prices:edit'" size="small" @click="openEdit(row)">编辑</el-button>
            <el-button v-if="row.status === '草稿'" v-permission="'purchase_prices:edit'" size="small" @click="handleSubmit(row)">提交</el-button>
            <el-button v-if="row.status === '待审核'" v-permission="'purchase_prices:audit'" size="small" type="primary" @click="handleApprove(row)">审批</el-button>
            <el-button v-if="row.status === '已生效'" v-permission="'purchase_prices:audit'" size="small" @click="handleVoid(row)">作废</el-button>
            <el-button v-if="row.status !== '已生效'" v-permission="'purchase_prices:delete'" size="small" type="danger" @click="handleDelete(row)">删除</el-button>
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

    <el-dialog v-model="dialogVisible" :title="dialogTitle" width="760px">
      <el-form :model="form" label-width="100px">
        <el-row :gutter="12">
          <el-col :span="12">
            <el-form-item label="生效日期" required>
              <el-date-picker v-model="form.effective_date" type="date" value-format="YYYY-MM-DD" :disabled="readonly" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="备注"><el-input v-model="form.remark" :disabled="readonly" /></el-form-item>
          </el-col>
        </el-row>

        <el-table :data="form.items" border size="small">
          <el-table-column label="品种" width="150">
            <template #default="{ row }">
              <el-input v-model="row.variety" :disabled="readonly" placeholder="如 青竹梅" />
            </template>
          </el-table-column>
          <el-table-column label="等级" width="120">
            <template #default="{ row }">
              <el-select v-model="row.grade" :disabled="readonly">
                <el-option v-for="g in grades" :key="g" :label="g" :value="g" />
              </el-select>
            </template>
          </el-table-column>
          <el-table-column label="收购价(元/kg)" width="160">
            <template #default="{ row }">
              <el-input-number v-model="row.unit_price" :min="0.01" :precision="2" :disabled="readonly" style="width: 100%" />
            </template>
          </el-table-column>
          <el-table-column label="偏离阈值(%)" width="130">
            <template #default="{ row }">
              <el-input-number v-model="row.deviation_threshold" :min="1" :max="100" :disabled="readonly" style="width: 100%" />
            </template>
          </el-table-column>
          <el-table-column v-if="!readonly" label="操作" width="80">
            <template #default="{ $index }">
              <el-button size="small" type="danger" @click="removeItem($index)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
        <el-button v-if="!readonly" class="add-row" @click="addItem">添加一行</el-button>

        <el-divider content-position="left">取价预览</el-divider>
        <div class="quote">
          <el-input v-model="quote.variety" placeholder="品种" style="width: 140px" />
          <el-select v-model="quote.grade" style="width: 110px">
            <el-option v-for="g in grades" :key="g" :label="g" :value="g" />
          </el-select>
          <el-input-number v-model="quote.manual" :min="0" :precision="2" placeholder="手工价(可空)" style="width: 150px" />
          <el-button @click="doQuote">试算</el-button>
          <span v-if="quoteResult" class="quote-result">
            {{ quoteResult.unit_price }} 元/kg（{{ quoteResult.source }}）
            <el-tag v-if="quoteResult.pending_approval" type="warning" size="small">需审批</el-tag>
            <span v-if="quoteResult.source === '手工'"> 偏离 {{ quoteResult.deviation_ratio }}%</span>
          </span>
        </div>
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
  getPriceList, getPrice, createPrice, updatePrice, deletePrice,
  submitPrice, approvePrice, voidPrice, quotePrice,
} from '@/api'
import EmptyState from '@/components/EmptyState.vue'

const statuses = ['草稿', '待审核', '已生效', '已失效']
const grades = ['特级', '一级', '二级', '统果']

const { list, total, loading, query, page, pageSize, fetch, search, reset, handlePageChange, handleSizeChange } =
  usePagedList({
    fetcher: getPriceList,
    query: { keyword: '', status: '' },
  })

const dialogVisible = ref(false)
const isEdit = ref(false)
const readonly = ref(false)
const submitting = ref(false)
const dialogTitle = computed(() => (readonly.value ? '价格表详情' : isEdit.value ? '编辑价格表' : '新增价格表'))

const emptyForm = () => ({
  id: null, effective_date: '', remark: '',
  items: [{ variety: '青竹梅', grade: '一级', unit_price: 1, deviation_threshold: 10 }],
})
const form = reactive(emptyForm())

const quote = reactive({ variety: '', grade: '一级', manual: 0 })
const quoteResult = ref(null)

function formatDate(v) {
  return (v || '').slice(0, 10)
}

function statusTag(s) {
  return { 草稿: 'info', 待审核: 'warning', 已生效: 'success', 已失效: 'info' }[s] || 'info'
}

function openCreate() {
  isEdit.value = false
  readonly.value = false
  Object.assign(form, emptyForm())
  dialogVisible.value = true
}

async function openEdit(row) {
  await loadDetail(row.id)
  isEdit.value = true
  readonly.value = false
  dialogVisible.value = true
}

async function openDetail(row) {
  await loadDetail(row.id)
  isEdit.value = false
  readonly.value = true
  dialogVisible.value = true
}

async function loadDetail(id) {
  const res = await getPrice(id)
  const data = res.data || {}
  Object.assign(form, {
    id: data.id,
    effective_date: formatDate(data.effective_date),
    remark: data.remark || '',
    items: (data.items || []).map((i) => ({
      variety: i.variety, grade: i.grade, unit_price: i.unit_price, deviation_threshold: i.deviation_threshold,
    })),
  })
  if (!form.items.length) form.items.push({ variety: '', grade: '一级', unit_price: 1, deviation_threshold: 10 })
}

function addItem() {
  form.items.push({ variety: '', grade: '一级', unit_price: 1, deviation_threshold: 10 })
}

function removeItem(index) {
  form.items.splice(index, 1)
}

async function handleSave() {
  if (!form.effective_date) return ElMessage.warning('请选择生效日期')
  if (!form.items.length) return ElMessage.warning('至少需要一行价格')
  submitting.value = true
  try {
    const payload = {
      effective_date: `${form.effective_date}T00:00:00+08:00`,
      remark: form.remark,
      items: form.items,
    }
    if (isEdit.value) {
      await updatePrice(form.id, payload)
      ElMessage.success('已保存')
    } else {
      await createPrice(payload)
      ElMessage.success('已创建草稿')
    }
    dialogVisible.value = false
    fetch()
  } finally {
    submitting.value = false
  }
}

function handleSubmit(row) {
  ElMessageBox.confirm(`提交价格表「${row.code}」审核？`, '提示').then(async () => {
    await submitPrice(row.id)
    ElMessage.success('已提交')
    fetch()
  }).catch(() => {})
}

function handleApprove(row) {
  ElMessageBox.confirm('审批通过后该价格立即生效，同品种同等级旧价自动失效。', '确认审批', { type: 'warning' })
    .then(async () => {
      await approvePrice(row.id)
      ElMessage.success('已生效')
      fetch()
    })
    .catch(() => {})
}

function handleVoid(row) {
  ElMessageBox.confirm('作废后该价格不再参与取价，确定？', '提示', { type: 'warning' })
    .then(async () => {
      await voidPrice(row.id)
      ElMessage.success('已作废')
      fetch()
    })
    .catch(() => {})
}

function handleDelete(row) {
  ElMessageBox.confirm(`删除价格表「${row.code}」？`, '警告', { type: 'warning' })
    .then(async () => {
      await deletePrice(row.id)
      ElMessage.success('已删除')
      fetch()
    })
    .catch(() => {})
}

async function doQuote() {
  if (!quote.variety) return ElMessage.warning('请输入品种')
  const res = await quotePrice({
    variety: quote.variety,
    grade: quote.grade,
    manual: quote.manual || undefined,
    date: form.effective_date || undefined,
  })
  quoteResult.value = res.data
}
</script>

<style scoped>
.toolbar { display: flex; align-items: center; gap: 8px; margin-bottom: 16px; flex-wrap: wrap; }
.spacer { flex: 1; }
.pager { margin-top: 16px; justify-content: flex-end; }
.add-row { margin-top: 8px; }
.quote { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
.quote-result { color: #303133; font-weight: 600; }
</style>
