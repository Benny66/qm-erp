<template>
  <div>
    <el-card shadow="never">
      <div class="toolbar">
        <el-input v-model="query.keyword" placeholder="编码 / 名称 / 电话 / 产地" clearable style="width: 220px" @keyup.enter="search" />
        <el-select v-model="query.type" placeholder="全部类型" clearable style="width: 140px">
          <el-option v-for="t in types" :key="t" :label="t" :value="t" />
        </el-select>
        <el-select v-model="query.assessment" placeholder="全部评估" clearable style="width: 130px">
          <el-option v-for="a in assessments" :key="a" :label="a" :value="a" />
        </el-select>
        <el-button type="primary" @click="search">查询</el-button>
        <el-button @click="reset">重置</el-button>
        <div class="spacer" />
        <el-button v-permission="'suppliers:create'" type="primary" @click="openCreate">新增供应商</el-button>
        <el-button v-permission="'suppliers:create'" @click="handleDownloadTemplate">导入模板</el-button>
        <el-upload
          v-permission="'suppliers:create'"
          :show-file-list="false"
          :http-request="handleImport"
          accept=".xlsx"
          style="display: inline-block"
        >
          <el-button>导入</el-button>
        </el-upload>
      </div>

      <el-table :data="list" v-loading="loading" border>
        <el-table-column prop="code" label="编码" width="110" />
        <el-table-column prop="name" label="名称" min-width="160" show-overflow-tooltip />
        <el-table-column prop="type" label="类型" width="110" />
        <el-table-column prop="origin" label="产地" width="130" show-overflow-tooltip />
        <el-table-column prop="contact" label="联系人" width="100" />
        <el-table-column prop="phone" label="电话" width="130" />
        <el-table-column prop="settle_type" label="结算方式" width="110" />
        <el-table-column label="评估状态" width="100">
          <template #default="{ row }">
            <el-tag :type="assessmentTag(row.assessment_status)" size="small">{{ row.assessment_status }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'info'" size="small">{{ row.status === 1 ? '启用' : '停用' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="230" fixed="right">
          <template #default="{ row }">
            <el-button v-permission="'suppliers:edit'" size="small" @click="openEdit(row)">编辑</el-button>
            <el-button v-permission="'suppliers:edit'" size="small" @click="toggleStatus(row)">{{ row.status === 1 ? '停用' : '启用' }}</el-button>
            <el-button v-permission="'suppliers:delete'" size="small" type="danger" @click="handleDelete(row)">删除</el-button>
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

    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑供应商' : '新增供应商'" width="700px">
      <el-form :model="form" label-width="110px">
        <el-row :gutter="12">
          <el-col :span="12">
            <el-form-item label="名称" required><el-input v-model="form.name" /></el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="类型" required>
              <el-select v-model="form.type" style="width: 100%">
                <el-option v-for="t in types" :key="t" :label="t" :value="t" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col v-if="form.type === '企业供应商'" :span="12">
            <el-form-item label="统一社会信用代码" required><el-input v-model="form.credit_code" /></el-form-item>
          </el-col>
          <el-col v-if="form.type === '农户'" :span="12">
            <el-form-item label="身份证号"><el-input v-model="form.id_card" /></el-form-item>
          </el-col>
          <el-col v-if="needOrigin" :span="12">
            <el-form-item label="产地" required><el-input v-model="form.origin" /></el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="供应品种"><el-input v-model="form.varieties" placeholder="如 青竹梅、白粉梅" /></el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="联系人" required><el-input v-model="form.contact" /></el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="电话" required><el-input v-model="form.phone" /></el-form-item>
          </el-col>
          <el-col :span="24">
            <el-form-item label="地址" required><el-input v-model="form.address" /></el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="结算方式" required>
              <el-select v-model="form.settle_type" style="width: 100%">
                <el-option label="现款" value="现款" />
                <el-option label="合作社代结" value="合作社代结" />
                <el-option label="账期" value="账期" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col v-if="form.settle_type === '账期'" :span="12">
            <el-form-item label="账期天数" required><el-input-number v-model="form.settle_days" :min="1" style="width: 100%" /></el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="收款账号"><el-input v-model="form.bank_account" /></el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="评估状态" required>
              <el-select v-model="form.assessment_status" style="width: 100%">
                <el-option v-for="a in assessments" :key="a" :label="a" :value="a" />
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
import { computed, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { usePagedList } from '@/composables/usePagedList'
import { saveResponseFile, toUploadFormData } from '@/utils/file'
import {
  getSupplierList, createSupplier, updateSupplier, deleteSupplier, setSupplierStatus,
  getSupplierTemplate, importSuppliers,
} from '@/api'

const types = ['农户', '合作社', '中间商', '企业供应商']
const assessments = ['合格', '观察', '暂停', '黑名单']

const { list, total, loading, query, page, pageSize, fetch, search, reset, handlePageChange, handleSizeChange } =
  usePagedList({
    fetcher: getSupplierList,
    query: { keyword: '', type: '', assessment: '' },
  })

const needOrigin = computed(() => ['农户', '合作社'].includes(form.type))

const dialogVisible = ref(false)
const isEdit = ref(false)
const submitting = ref(false)

const emptyForm = () => ({
  id: null, name: '', type: '农户', credit_code: '', id_card: '', contact: '', phone: '',
  address: '', origin: '', varieties: '', settle_type: '现款', settle_days: 0, bank_account: '',
  assessment_status: '观察', status: 1, remark: '',
})
const form = reactive(emptyForm())

function assessmentTag(v) {
  return { 合格: 'success', 观察: 'warning', 暂停: 'danger', 黑名单: 'info' }[v] || 'info'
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
  if (!form.name) return ElMessage.warning('请输入供应商名称')
  if (!form.contact || !form.phone || !form.address) return ElMessage.warning('联系人、电话、地址为进货查验必填项')
  submitting.value = true
  try {
    if (isEdit.value) {
      await updateSupplier(form.id, form)
      ElMessage.success('更新成功')
    } else {
      await createSupplier(form)
      ElMessage.success('创建成功')
    }
    dialogVisible.value = false
    fetch()
  } finally {
    submitting.value = false
  }
}

function toggleStatus(row) {
  const next = row.status === 1 ? 0 : 1
  setSupplierStatus(row.id, { status: next }).then(() => {
    ElMessage.success(next === 1 ? '已启用' : '已停用')
    fetch()
  })
}

function handleDelete(row) {
  ElMessageBox.confirm(`确定删除供应商「${row.name}」？已有收购单时会被拒绝。`, '警告', { type: 'warning' })
    .then(async () => {
      await deleteSupplier(row.id)
      ElMessage.success('删除成功')
      fetch()
    })
    .catch(() => {})
}

async function handleDownloadTemplate() {
  const res = await getSupplierTemplate()
  saveResponseFile(res, '供应商导入模板.xlsx')
}

async function handleImport(option) {
  try {
    const res = await importSuppliers(toUploadFormData(option.file))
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
</style>
