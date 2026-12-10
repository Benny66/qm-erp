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
        <template #empty>
          <EmptyState
            illustration="master"
            size="sm"
            title="暂无供应商档案"
            description="新增供应商后，收购开单和结算可以直接选择"
          />
        </template>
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
        <el-table-column label="操作" width="300" fixed="right">
          <template #default="{ row }">
            <el-button size="small" @click="openArchive(row)">档案</el-button>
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

    <!-- 供应商档案：资质附件 + 评估记录 -->
    <el-drawer v-model="archiveVisible" :title="`供应商档案：${archiveSupplier?.name || ''}`" size="760px">
      <el-tabs v-model="archiveTab">
        <el-tab-pane label="资质附件" name="attachments">
          <el-upload
            v-permission="'suppliers:edit'"
            :show-file-list="false"
            :http-request="handleQualificationUpload"
            accept=".jpg,.jpeg,.png,.pdf"
            class="upload-row"
          >
            <el-button type="primary" size="small">上传资质附件</el-button>
          </el-upload>
          <el-table :data="qualificationFiles" border size="small" empty-text="暂无资质附件">
            <el-table-column prop="file_name" label="文件名" min-width="220" />
            <el-table-column label="大小" width="100">
              <template #default="{ row }">{{ (row.file_size / 1024).toFixed(1) }} KB</template>
            </el-table-column>
            <el-table-column label="操作" width="90">
              <template #default="{ row }">
                <el-button size="small" @click="handleDownload(row)">下载</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>

        <el-tab-pane label="评估记录" name="evaluations">
          <el-button v-permission="'suppliers:edit'" type="primary" size="small" class="upload-row" @click="openEvaluation">
            新增评估
          </el-button>
          <el-table :data="evaluations" border size="small" empty-text="暂无评估记录">
            <el-table-column label="评估日期" width="110">
              <template #default="{ row }">{{ String(row.evaluated_at || '').slice(0, 10) }}</template>
            </el-table-column>
            <el-table-column prop="conclusion" label="结论" width="90" />
            <el-table-column prop="evaluator_name" label="评估人" width="100" />
            <el-table-column prop="remark" label="说明" min-width="180" show-overflow-tooltip />
            <el-table-column label="操作" width="100">
              <template #default="{ row }">
                <el-button size="small" @click="openEvalAttachments(row)">附件</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>
      </el-tabs>
    </el-drawer>

    <!-- 新增评估 -->
    <el-dialog v-model="evaluationVisible" title="新增供应商评估" width="480px">
      <el-form :model="evaluationForm" label-width="90px">
        <el-form-item label="评估日期" required>
          <el-date-picker v-model="evaluationForm.evaluated_at" type="date" value-format="YYYY-MM-DD" style="width: 100%" />
        </el-form-item>
        <el-form-item label="评估结论" required>
          <el-select v-model="evaluationForm.conclusion" style="width: 100%">
            <el-option v-for="a in assessments" :key="a" :label="a" :value="a" />
          </el-select>
        </el-form-item>
        <el-form-item label="评估说明">
          <el-input v-model="evaluationForm.remark" type="textarea" :rows="3" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="evaluationVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="submitEvaluation">保存</el-button>
      </template>
    </el-dialog>

    <!-- 评估附件 -->
    <el-dialog v-model="evalAttachVisible" title="评估附件" width="520px">
      <el-upload
        v-permission="'suppliers:edit'"
        :show-file-list="false"
        :http-request="handleEvalUpload"
        accept=".jpg,.jpeg,.png,.pdf"
        class="upload-row"
      >
        <el-button type="primary" size="small">上传附件</el-button>
      </el-upload>
      <el-table :data="evalAttachments" border size="small" empty-text="暂无附件">
        <el-table-column prop="file_name" label="文件名" min-width="200" />
        <el-table-column label="大小" width="90">
          <template #default="{ row }">{{ (row.file_size / 1024).toFixed(1) }} KB</template>
        </el-table-column>
        <el-table-column label="操作" width="80">
          <template #default="{ row }">
            <el-button size="small" @click="handleDownload(row)">下载</el-button>
          </template>
        </el-table-column>
      </el-table>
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
  getSupplierTemplate, importSuppliers, getSupplierEvaluations, createSupplierEvaluation,
  getAttachments, uploadAttachment, downloadAttachment,
} from '@/api'
import EmptyState from '@/components/EmptyState.vue'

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

// ===== 供应商档案：资质附件 / 评估记录 =====
const archiveVisible = ref(false)
const archiveSupplier = ref(null)
const archiveTab = ref('attachments')
const qualificationFiles = ref([])
const evaluations = ref([])
const evaluationVisible = ref(false)
const evaluationForm = reactive({ evaluated_at: '', conclusion: '合格', remark: '' })
const evalAttachVisible = ref(false)
const evalTarget = ref(null)
const evalAttachments = ref([])

async function openArchive(row) {
  archiveSupplier.value = row
  archiveTab.value = 'attachments'
  archiveVisible.value = true
  qualificationFiles.value = []
  evaluations.value = []
  await Promise.all([loadQualificationFiles(row.id), loadEvaluations(row.id)])
}

async function loadQualificationFiles(supplierId) {
  const res = await getAttachments({ owner_type: 'supplier', owner_id: supplierId })
  qualificationFiles.value = Array.isArray(res?.data) ? res.data : []
}

async function loadEvaluations(supplierId) {
  const res = await getSupplierEvaluations(supplierId)
  evaluations.value = Array.isArray(res?.data) ? res.data : []
}

async function handleQualificationUpload(option) {
  await uploadAttachment(toUploadFormData(option.file, {
    owner_type: 'supplier',
    owner_id: archiveSupplier.value.id,
  }))
  ElMessage.success('资质附件已上传')
  await loadQualificationFiles(archiveSupplier.value.id)
}

function openEvaluation() {
  const today = new Date().toISOString().slice(0, 10)
  Object.assign(evaluationForm, { evaluated_at: today, conclusion: '合格', remark: '' })
  evaluationVisible.value = true
}

async function submitEvaluation() {
  if (!evaluationForm.evaluated_at) return ElMessage.warning('请选择评估日期')
  submitting.value = true
  try {
    await createSupplierEvaluation(archiveSupplier.value.id, { ...evaluationForm })
    ElMessage.success('评估记录已保存')
    evaluationVisible.value = false
    await loadEvaluations(archiveSupplier.value.id)
  } finally {
    submitting.value = false
  }
}

async function openEvalAttachments(row) {
  evalTarget.value = row
  evalAttachVisible.value = true
  evalAttachments.value = []
  const res = await getAttachments({ owner_type: 'supplier_evaluation', owner_id: row.id })
  evalAttachments.value = Array.isArray(res?.data) ? res.data : []
}

async function handleEvalUpload(option) {
  await uploadAttachment(toUploadFormData(option.file, {
    owner_type: 'supplier_evaluation',
    owner_id: evalTarget.value.id,
  }))
  ElMessage.success('评估附件已上传')
  await openEvalAttachments(evalTarget.value)
}

async function handleDownload(file) {
  const res = await downloadAttachment(file.id)
  const url = URL.createObjectURL(new Blob([res.data]))
  const a = document.createElement('a')
  a.href = url
  a.download = file.file_name
  a.click()
  URL.revokeObjectURL(url)
}
</script>

<style scoped>
.toolbar { display: flex; align-items: center; gap: 8px; margin-bottom: 16px; flex-wrap: wrap; }
.spacer { flex: 1; }
.pager { margin-top: 16px; justify-content: flex-end; }
.upload-row { margin-bottom: 12px; }
</style>
