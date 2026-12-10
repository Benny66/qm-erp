<template>
  <div>
    <el-card shadow="never">
      <div class="toolbar">
        <el-input
          v-model="query.keyword"
          placeholder="编码 / 名称 / 品种 / 规格"
          clearable
          style="width: 220px"
          @keyup.enter="search"
        />
        <el-select v-model="query.category" placeholder="全部大类" clearable style="width: 150px">
          <el-option v-for="c in categories" :key="c" :label="c" :value="c" />
        </el-select>
        <el-select v-model="query.status" placeholder="全部状态" clearable style="width: 120px">
          <el-option label="启用" :value="1" />
          <el-option label="停用" :value="0" />
        </el-select>
        <el-button type="primary" @click="search">查询</el-button>
        <el-button @click="reset">重置</el-button>
        <div class="spacer" />
        <el-button v-permission="'materials:create'" type="primary" @click="openCreate">新增物料</el-button>
        <el-button v-permission="'materials:create'" @click="handleDownloadTemplate">导入模板</el-button>
        <el-upload
          v-permission="'materials:create'"
          :show-file-list="false"
          :http-request="handleImport"
          accept=".xlsx"
          style="display: inline-block; margin: 0 8px"
        >
          <el-button>导入</el-button>
        </el-upload>
        <el-button v-permission="'materials:view'" @click="handleExport">导出</el-button>
      </div>

      <el-table :data="list" v-loading="loading" border>
        <template #empty>
          <EmptyState
            illustration="master"
            size="sm"
            title="暂无物料档案"
            description="新增物料后，配方和库存会引用这里的编码"
          />
        </template>
        <el-table-column prop="code" label="物料编码" width="130" />
        <el-table-column prop="name" label="物料名称" min-width="170" show-overflow-tooltip />
        <el-table-column prop="category" label="大类" width="100" />
        <el-table-column prop="sub_category" label="子类" width="110" show-overflow-tooltip />
        <el-table-column prop="variety" label="品种" width="100" />
        <el-table-column prop="spec" label="规格" width="120" show-overflow-tooltip />
        <el-table-column prop="base_unit" label="基本单位" width="90" />
        <el-table-column label="保质期" width="90">
          <template #default="{ row }">{{ row.shelf_life_days ? `${row.shelf_life_days} 天` : '-' }}</template>
        </el-table-column>
        <el-table-column label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'info'" size="small">
              {{ row.status === 1 ? '启用' : '停用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="220" fixed="right">
          <template #default="{ row }">
            <el-button v-permission="'materials:edit'" size="small" @click="openEdit(row)">编辑</el-button>
            <el-button v-permission="'materials:edit'" size="small" @click="toggleStatus(row)">
              {{ row.status === 1 ? '停用' : '启用' }}
            </el-button>
            <el-button v-permission="'materials:delete'" size="small" type="danger" @click="handleDelete(row)">删除</el-button>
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

    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑物料' : '新增物料'" width="720px">
      <el-form :model="form" label-width="110px">
        <el-row :gutter="12">
          <el-col :span="12">
            <el-form-item label="物料名称" required>
              <el-input v-model="form.name" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="大类" required>
              <el-select v-model="form.category" style="width: 100%">
                <el-option v-for="c in categories" :key="c" :label="c" :value="c" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="子类编码">
              <el-input v-model="form.sub_code" maxlength="2" placeholder="2 位，默认 00" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="子类名称">
              <el-input v-model="form.sub_category" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="品种" :required="form.category === '鲜果'">
              <el-input v-model="form.variety" placeholder="如 青竹梅 / 白粉梅" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="规格" :required="form.category === '成品'">
              <el-input v-model="form.spec" placeholder="如 108g/袋" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="基本单位" required>
              <el-input v-model="form.base_unit" placeholder="kg / 袋 / 瓶" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="辅助单位">
              <el-input v-model="form.aux_unit" placeholder="如 件" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="换算比例">
              <el-input-number v-model="form.aux_ratio" :min="0" :precision="4" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="保质期(天)">
              <el-input-number v-model="form.shelf_life_days" :min="0" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="陈化期(天)">
              <el-input-number v-model="form.aging_days" :min="0" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="执行标准" :required="form.category === '成品'">
              <el-input v-model="form.exec_standard" placeholder="如 GB 14884" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="SC 许可类别" :required="form.category === '成品'">
              <el-input v-model="form.sc_category" placeholder="1701 蜜饯 / 1702 水果制品 / 酒类" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="地理标志授权">
              <el-input v-model="form.geo_indication_auth" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="状态">
              <el-switch v-model="form.status" :active-value="1" :inactive-value="0" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-form-item label="备注">
          <el-input v-model="form.remark" type="textarea" :rows="2" />
        </el-form-item>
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
import { saveResponseFile, toUploadFormData } from '@/utils/file'
import {
  getMaterialList, createMaterial, updateMaterial, deleteMaterial, setMaterialStatus,
  getMaterialTemplate, exportMaterials, importMaterials,
} from '@/api'
import EmptyState from '@/components/EmptyState.vue'

const categories = ['鲜果', '梅坯', '在制品', '成品', '辅料', '食品添加剂', '包材', '副产品', '其他']

const { list, total, loading, query, page, pageSize, fetch, search, reset, handlePageChange, handleSizeChange } =
  usePagedList({
    fetcher: getMaterialList,
    query: { keyword: '', category: '', status: '' },
  })

const dialogVisible = ref(false)
const isEdit = ref(false)
const submitting = ref(false)

const emptyForm = () => ({
  id: null, name: '', category: '鲜果', sub_code: '', sub_category: '', variety: '', brand: '',
  spec: '', base_unit: 'kg', aux_unit: '', aux_ratio: 0, shelf_life_days: 0, aging_days: 0,
  storage_condition: '', batch_managed: true, expiry_managed: true, exec_standard: '',
  sc_category: '', geo_indication_auth: '', status: 1, remark: '',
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
  if (!form.name) return ElMessage.warning('请输入物料名称')
  if (!form.base_unit) return ElMessage.warning('请输入基本单位')
  submitting.value = true
  try {
    if (isEdit.value) {
      await updateMaterial(form.id, form)
      ElMessage.success('更新成功')
    } else {
      await createMaterial(form)
      ElMessage.success('创建成功')
    }
    dialogVisible.value = false
    fetch()
  } catch (e) {
    // 后端逐行校验错误已由拦截器提示
  } finally {
    submitting.value = false
  }
}

function toggleStatus(row) {
  const next = row.status === 1 ? 0 : 1
  setMaterialStatus(row.id, { status: next }).then(() => {
    ElMessage.success(next === 1 ? '已启用' : '已停用')
    fetch()
  })
}

function handleDelete(row) {
  ElMessageBox.confirm(`确定删除物料「${row.name}」？已被批次引用时会被拒绝。`, '警告', { type: 'warning' })
    .then(async () => {
      await deleteMaterial(row.id)
      ElMessage.success('删除成功')
      fetch()
    })
    .catch(() => {})
}

async function handleDownloadTemplate() {
  const res = await getMaterialTemplate()
  saveResponseFile(res, '物料导入模板.xlsx')
}

async function handleImport(option) {
  try {
    const res = await importMaterials(toUploadFormData(option.file))
    ElMessage.success(`导入成功：${res.data.count} 条`)
    fetch()
  } catch (e) {
    // 逐行错误由拦截器提示（含行号）
  }
}

async function handleExport() {
  const res = await exportMaterials({
    keyword: query.keyword || undefined,
    category: query.category || undefined,
    status: query.status === '' ? undefined : query.status,
  })
  saveResponseFile(res, '物料列表.xlsx')
}
</script>

<style scoped>
.toolbar {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 16px;
  flex-wrap: wrap;
}
.spacer {
  flex: 1;
}
.pager {
  margin-top: 16px;
  justify-content: flex-end;
}
</style>
