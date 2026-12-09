<template>
  <div>
    <el-card shadow="never">
      <div class="toolbar">
        <el-select v-model="inspectionType" placeholder="检验类型" clearable style="width: 140px"><el-option v-for="t in types" :key="t" :label="t" :value="t" /></el-select>
        <el-button type="primary" @click="load">查询</el-button>
        <div class="spacer" />
        <el-button v-permission="'qc_schemes:edit'" type="primary" @click="openCreate">新建方案</el-button>
      </div>
      <el-table :data="list" v-loading="loading" border>
        <el-table-column prop="code" label="编码" width="120" />
        <el-table-column prop="name" label="名称" min-width="180" />
        <el-table-column prop="inspection_type" label="检验类型" width="110" />
        <el-table-column prop="material_category" label="物料类别" width="110" />
        <el-table-column prop="version" label="版本" width="70" />
        <el-table-column prop="status" label="状态" width="90" />
        <el-table-column label="操作" width="220">
          <template #default="{ row }">
            <el-button size="small" @click="openDetail(row)">详情</el-button>
            <el-button v-if="row.status === '草稿'" v-permission="'qc_schemes:edit'" size="small" @click="submit(row)">提交</el-button>
            <el-button v-if="row.status === '待审核'" v-permission="'qc_schemes:approve'" size="small" type="primary" @click="approve(row)">审批</el-button>
          </template>
        </el-table-column>
      </el-table>
      <el-pagination class="pager" :current-page="page" :page-size="size" :total="total" layout="total, prev, pager, next" @current-change="(p) => { page = p; load() }" />
    </el-card>

    <el-dialog v-model="visible" title="新建检验方案" width="760px">
      <el-form label-width="100px">
        <el-row :gutter="12">
          <el-col :span="12"><el-form-item label="编码"><el-input v-model="form.code" /></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="名称"><el-input v-model="form.name" /></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="检验类型"><el-select v-model="form.inspection_type"><el-option v-for="t in types" :key="t" :label="t" :value="t" /></el-select></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="物料类别"><el-input v-model="form.material_category" placeholder="可空=通用" /></el-form-item></el-col>
        </el-row>
        <el-divider content-position="left">项目与判定规则</el-divider>
        <div v-for="(it, i) in form.items" :key="i" class="item-row">
          <el-select v-model="it.item_id" filterable placeholder="检验项目" style="width: 200px"><el-option v-for="q in qcItems" :key="q.id" :label="`${q.code} ${q.name}`" :value="q.id" /></el-select>
          <el-checkbox v-model="it.required">必检</el-checkbox>
          <el-input-number v-model="it.min_value" :precision="3" placeholder="下限" />
          <el-input-number v-model="it.max_value" :precision="3" placeholder="上限" />
          <el-button link type="danger" @click="form.items.splice(i, 1)">删除</el-button>
        </div>
        <el-button link type="primary" @click="form.items.push({ item_id: null, required: true, rule_type: 'range', min_value: 0, max_value: 0 })">+ 添加项目</el-button>
      </el-form>
      <template #footer><el-button @click="visible = false">取消</el-button><el-button type="primary" @click="save">保存</el-button></template>
    </el-dialog>

    <el-dialog v-model="detailVisible" title="检验方案" width="640px">
      <template v-if="detail">
        <el-descriptions :column="2" border><el-descriptions-item label="编码">{{ detail.scheme.code }}</el-descriptions-item><el-descriptions-item label="版本">v{{ detail.scheme.version }}</el-descriptions-item></el-descriptions>
        <el-table :data="detail.items" border class="mt"><el-table-column prop="item_name" label="项目" /><el-table-column prop="required" label="必检" width="70"><template #default="{ row }">{{ row.required ? '是' : '否' }}</template></el-table-column><el-table-column label="区间" width="160"><template #default="{ row }">{{ row.min_value }} ~ {{ row.max_value }}</template></el-table-column></el-table>
      </template>
    </el-dialog>
  </div>
</template>
<script setup>
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { getQcSchemeList, getQcScheme, createQcScheme, submitQcScheme, approveQcScheme, getQcItemList } from '@/api'
const types = ['原料辅料','过程检验','成品出厂']
const list = ref([]); const loading = ref(false); const inspectionType = ref(''); const page = ref(1); const size = ref(20); const total = ref(0)
const visible = ref(false); const detailVisible = ref(false); const detail = ref(null); const qcItems = ref([])
const form = reactive({ code: '', name: '', inspection_type: '过程检验', material_category: '', items: [{ item_id: null, required: true, rule_type: 'range', min_value: 0, max_value: 0 }] })
async function load() { loading.value = true; try { const body = await getQcSchemeList({ inspection_type: inspectionType.value, page: page.value, page_size: size.value }); const res = body.data || {}; list.value = res.list || []; total.value = res.total || 0 } finally { loading.value = false } }
async function openCreate() { qcItems.value = await getQcItemList({}); visible.value = true }
async function save() { if (!form.code || !form.name) return ElMessage.warning('请填写编码与名称'); await createQcScheme(form); ElMessage.success('已创建'); visible.value = false; load() }
async function submit(row) { await submitQcScheme(row.id); ElMessage.success('已提交'); load() }
async function approve(row) { await approveQcScheme(row.id); ElMessage.success('已生效'); load() }
async function openDetail(row) { const body = await getQcScheme(row.id); detail.value = body.data; detailVisible.value = true }
onMounted(load)
</script>
<style scoped>.toolbar { display: flex; gap: 8px; margin-bottom: 12px; } .spacer { flex: 1; } .item-row { display: flex; gap: 8px; align-items: center; margin-bottom: 8px; } .pager { margin-top: 12px; justify-content: flex-end; } .mt { margin-top: 12px; }</style>
