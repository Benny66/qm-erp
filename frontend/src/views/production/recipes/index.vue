<template>
  <div>
    <el-card shadow="never">
      <div class="toolbar">
        <el-input v-model="keyword" placeholder="编码/名称" clearable style="width: 200px" @keyup.enter="load" />
        <el-select v-model="status" placeholder="全部状态" clearable style="width: 130px"><el-option v-for="s in ['草稿','待审核','已生效','已停用']" :key="s" :label="s" :value="s" /></el-select>
        <el-button type="primary" @click="load">查询</el-button>
        <div class="spacer" />
        <el-button v-permission="'recipes:create'" type="primary" @click="openCreate">新建配方</el-button>
      </div>
      <el-table :data="list" v-loading="loading" border>
        <el-table-column prop="code" label="编码" width="130" />
        <el-table-column prop="name" label="名称" min-width="160" />
        <el-table-column prop="version" label="版本" width="70" />
        <el-table-column prop="status" label="状态" width="90" />
        <el-table-column prop="secrecy_level" label="保密" width="90" />
        <el-table-column prop="std_batch_qty" label="标准批量" width="100" />
        <el-table-column label="操作" width="260">
          <template #default="{ row }">
            <el-button size="small" @click="$router.push(`/production/recipes/${row.id}`)">详情</el-button>
            <el-button v-if="row.status === '草稿'" v-permission="'recipes:edit'" size="small" @click="submit(row)">提交</el-button>
            <el-button v-if="row.status === '待审核'" v-permission="'recipes:approve'" size="small" type="primary" @click="approve(row)">审批</el-button>
          </template>
        </el-table-column>
      </el-table>
      <el-pagination class="pager" :current-page="page" :page-size="size" :total="total" layout="total, prev, pager, next" @current-change="(p) => { page = p; load() }" />
    </el-card>

    <el-dialog v-model="visible" title="新建配方" width="720px">
      <el-form label-width="100px">
        <el-row :gutter="12">
          <el-col :span="12"><el-form-item label="编码"><el-input v-model="form.code" /></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="名称"><el-input v-model="form.name" /></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="成品物料"><el-input-number v-model="form.product_id" :min="1" style="width: 100%" placeholder="物料ID" /></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="工序模板"><el-input-number v-model="form.template_id" :min="1" style="width: 100%" placeholder="模板ID" /></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="标准批量"><el-input-number v-model="form.stdBatchQty" :min="1" /></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="保密等级"><el-select v-model="form.secrecy_level"><el-option v-for="s in ['公开','车间','品控','老板']" :key="s" :label="s" :value="s" /></el-select></el-form-item></el-col>
        </el-row>
        <el-divider content-position="left">物料行</el-divider>
        <div v-for="(it, i) in form.items" :key="i" class="item-row">
          <el-input-number v-model="it.material_id" :min="1" placeholder="物料ID" />
          <el-input-number v-model="it.qty" :min="0.001" :precision="3" placeholder="用量" />
          <el-input-number v-model="it.lossRate" :min="0" :precision="2" placeholder="损耗%" />
          <el-button link type="danger" @click="form.items.splice(i, 1)">删除</el-button>
        </div>
        <el-button link type="primary" @click="form.items.push({ material_id: null, qty: 0, lossRate: 0 })">+ 添加物料</el-button>
      </el-form>
      <template #footer><el-button @click="visible = false">取消</el-button><el-button type="primary" @click="save">保存</el-button></template>
    </el-dialog>
  </div>
</template>
<script setup>
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { getRecipeList, createRecipe, submitRecipe, approveRecipe } from '@/api'
const list = ref([]); const loading = ref(false); const keyword = ref(''); const status = ref('')
const page = ref(1); const size = ref(20); const total = ref(0); const visible = ref(false)
const form = reactive({ code: '', name: '', product_id: null, template_id: null, stdBatchQty: 1000, secrecy_level: '车间', items: [{ material_id: null, qty: 0, lossRate: 0 }] })
async function load() {
  loading.value = true
  try { const body = await getRecipeList({ keyword: keyword.value, status: status.value, page: page.value, page_size: size.value }); const res = body.data || {}; list.value = res.list || []; total.value = res.total || 0 } finally { loading.value = false }
}
function openCreate() { visible.value = true }
async function save() {
  if (!form.code || !form.name || !form.product_id || !form.template_id) return ElMessage.warning('请填写编码、名称、成品与模板')
  await createRecipe({ ...form, items: form.items.map((x) => ({ ...x, unit: '' })) })
  ElMessage.success('已创建'); visible.value = false; load()
}
async function submit(row) { await submitRecipe(row.id); ElMessage.success('已提交'); load() }
async function approve(row) { await approveRecipe(row.id); ElMessage.success('已生效'); load() }
onMounted(load)
</script>
<style scoped>.toolbar { display: flex; gap: 8px; margin-bottom: 12px; } .spacer { flex: 1; } .item-row { display: flex; gap: 8px; margin-bottom: 8px; } .pager { margin-top: 12px; justify-content: flex-end; }</style>
