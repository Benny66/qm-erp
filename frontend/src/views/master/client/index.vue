<template>
  <div>
    <el-card shadow="never">
      <div class="toolbar">
        <el-input v-model="query.keyword" placeholder="编码 / 名称 / 联系人 / 目的国" clearable style="width: 240px" @keyup.enter="search" />
        <el-select v-model="query.type" placeholder="全部类型" clearable style="width: 150px">
          <el-option v-for="t in types" :key="t" :label="t" :value="t" />
        </el-select>
        <el-button type="primary" @click="search">查询</el-button>
        <el-button @click="reset">重置</el-button>
        <div class="spacer" />
        <el-button v-permission="'customers:create'" type="primary" @click="openCreate">新增客户</el-button>
      </div>

      <el-table :data="list" v-loading="loading" border>
        <template #empty>
          <EmptyState
            illustration="master"
            size="sm"
            title="暂无客户档案"
            description="新增客户后，销售和发货单据可以选择"
          />
        </template>
        <el-table-column prop="code" label="编码" width="110" />
        <el-table-column prop="name" label="客户名称" min-width="180" show-overflow-tooltip />
        <el-table-column prop="type" label="类型" width="120" />
        <el-table-column prop="contact" label="联系人" width="100" />
        <el-table-column prop="phone" label="电话" width="130" />
        <el-table-column prop="trade_term" label="贸易条款" width="110" />
        <el-table-column prop="destination_country" label="目的国" width="110" />
        <el-table-column prop="currency" label="币种" width="80" />
        <el-table-column label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'info'" size="small">{{ row.status === 1 ? '启用' : '停用' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="{ row }">
            <el-button v-permission="'customers:edit'" size="small" @click="openEdit(row)">编辑</el-button>
            <el-button v-permission="'customers:delete'" size="small" type="danger" @click="handleDelete(row)">删除</el-button>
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

    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑客户' : '新增客户'" width="640px">
      <el-form :model="form" label-width="110px">
        <el-form-item label="客户名称" required><el-input v-model="form.name" /></el-form-item>
        <el-form-item label="客户类型" required>
          <el-select v-model="form.type" style="width: 100%">
            <el-option v-for="t in types" :key="t" :label="t" :value="t" />
          </el-select>
        </el-form-item>
        <el-row v-if="form.type === '出口贸易商'" :gutter="12">
          <el-col :span="12">
            <el-form-item label="贸易条款" required><el-input v-model="form.trade_term" placeholder="FOB / CIF" /></el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="目的国" required><el-input v-model="form.destination_country" /></el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="12">
          <el-col :span="12">
            <el-form-item label="联系人" required><el-input v-model="form.contact" /></el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="电话" required><el-input v-model="form.phone" /></el-form-item>
          </el-col>
        </el-row>
        <el-form-item label="地址" required><el-input v-model="form.address" /></el-form-item>
        <el-row :gutter="12">
          <el-col :span="12">
            <el-form-item label="结算币种" required>
              <el-select v-model="form.currency" style="width: 100%">
                <el-option label="CNY" value="CNY" />
                <el-option label="USD" value="USD" />
                <el-option label="HKD" value="HKD" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="状态">
              <el-switch v-model="form.status" :active-value="1" :inactive-value="0" />
            </el-form-item>
          </el-col>
        </el-row>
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
import { ElMessage, ElMessageBox } from 'element-plus'
import { usePagedList } from '@/composables/usePagedList'
import { getCustomerList, createCustomer, updateCustomer, deleteCustomer } from '@/api'
import EmptyState from '@/components/EmptyState.vue'

const types = ['内销经销商', '商超', '电商', '出口贸易商', '直营']

const { list, total, loading, query, page, pageSize, fetch, search, reset, handlePageChange, handleSizeChange } =
  usePagedList({
    fetcher: getCustomerList,
    query: { keyword: '', type: '' },
  })

const dialogVisible = ref(false)
const isEdit = ref(false)
const submitting = ref(false)

const emptyForm = () => ({
  id: null, name: '', type: '内销经销商', contact: '', phone: '', address: '',
  trade_term: '', destination_country: '', currency: 'CNY', status: 1, remark: '',
})
const form = reactive(emptyForm())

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
  if (!form.name) return ElMessage.warning('请输入客户名称')
  if (!form.contact || !form.phone || !form.address) return ElMessage.warning('联系人、电话、地址为必填项')
  submitting.value = true
  try {
    if (isEdit.value) {
      await updateCustomer(form.id, form)
      ElMessage.success('更新成功')
    } else {
      await createCustomer(form)
      ElMessage.success('创建成功')
    }
    dialogVisible.value = false
    fetch()
  } finally {
    submitting.value = false
  }
}

function handleDelete(row) {
  ElMessageBox.confirm(`确定删除客户「${row.name}」？`, '警告', { type: 'warning' })
    .then(async () => {
      await deleteCustomer(row.id)
      ElMessage.success('删除成功')
      fetch()
    })
    .catch(() => {})
}
</script>

<style scoped>
.toolbar { display: flex; align-items: center; gap: 8px; margin-bottom: 16px; flex-wrap: wrap; }
.spacer { flex: 1; }
.pager { margin-top: 16px; justify-content: flex-end; }
</style>
