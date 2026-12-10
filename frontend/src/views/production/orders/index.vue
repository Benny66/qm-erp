<template>
  <div>
    <el-card shadow="never">
      <div class="toolbar" data-tour="order-actions">
        <el-input v-model="keyword" placeholder="工单号" clearable style="width: 180px" @keyup.enter="load" />
        <el-select v-model="status" placeholder="全部状态" clearable style="width: 140px"><el-option v-for="s in statuses" :key="s" :label="s" :value="s" /></el-select>
        <el-button type="primary" @click="load">查询</el-button>
        <div class="spacer" />
        <el-button v-permission="'production_orders:create'" type="primary" @click="visible = true">新建工单</el-button>
      </div>
      <el-table :data="list" v-loading="loading" border data-tour="order-table">
        <template #empty>
          <EmptyState
            illustration="workorder"
            size="sm"
            title="暂无生产工单"
            description="从配方生成工单后，领料、报工和入库进度会在这里汇总"
          />
        </template>
        <el-table-column prop="serial_no" label="工单号" width="150" />
        <el-table-column prop="status" label="状态" width="110" />
        <el-table-column prop="plan_qty" label="计划量" width="100" />
        <el-table-column prop="actual_output" label="实际产出" width="100" />
        <el-table-column prop="actual_yield" label="达成率%" width="100" />
        <el-table-column prop="priority" label="优先级" width="80" />
        <el-table-column prop="order_type" label="类型" width="80" />
        <el-table-column label="操作" width="330" fixed="right">
          <template #default="{ row }">
            <el-button size="small" @click="openDetail(row)">详情</el-button>
            <el-button v-if="row.status === '草稿'" v-permission="'production_orders:edit'" size="small" type="primary" @click="changeStatus(row, '已下达')">下达</el-button>
            <el-button v-if="['已下达','领料中'].includes(row.status)" v-permission="'production_orders:issue'" size="small" type="primary" @click="issue(row)">领料</el-button>
            <el-button v-if="['领料中','加工中'].includes(row.status)" v-permission="'production_orders:report'" size="small" @click="openReport(row)">报工</el-button>
            <el-button v-if="row.status === '已完工待检'" v-permission="'inbound_orders:create'" size="small" type="primary" @click="inbound(row)">入库</el-button>
          </template>
        </el-table-column>
      </el-table>
      <el-pagination class="pager" :current-page="page" :page-size="size" :total="total" layout="total, prev, pager, next" @current-change="(p) => { page = p; load() }" />
    </el-card>

    <el-dialog v-model="visible" title="新建生产工单" width="560px">
      <el-form label-width="100px">
        <el-form-item label="成品物料"><LookupSelect v-model="form.product_id" :load="loadProducts" /></el-form-item>
        <el-form-item label="配方"><LookupSelect v-model="form.recipe_id" :load="loadRecipes" /></el-form-item>
        <el-form-item label="计划数量"><el-input-number v-model="form.plan_qty" :min="0.01" :precision="2" /></el-form-item>
        <el-form-item label="优先级"><el-select v-model="form.priority"><el-option v-for="p in ['高','中','低']" :key="p" :label="p" :value="p" /></el-select></el-form-item>
        <el-form-item label="计划开始"><el-date-picker v-model="form.plan_start" type="date" value-format="YYYY-MM-DD" /></el-form-item>
        <el-form-item label="计划完成"><el-date-picker v-model="form.plan_end" type="date" value-format="YYYY-MM-DD" /></el-form-item>
        <el-form-item label="备注"><el-input v-model="form.remark" type="textarea" /></el-form-item>
      </el-form>
      <template #footer><el-button @click="visible = false">取消</el-button><el-button type="primary" @click="save">创建</el-button></template>
    </el-dialog>

    <el-drawer v-model="detailVisible" title="工单详情" size="720px">
      <template v-if="detail">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="工单号">{{ detail.order.serial_no }}</el-descriptions-item>
          <el-descriptions-item label="状态">{{ detail.order.status }}</el-descriptions-item>
          <el-descriptions-item label="成品">{{ detail.product_name }}</el-descriptions-item>
          <el-descriptions-item label="配方">v{{ detail.order.recipe_version }}</el-descriptions-item>
          <el-descriptions-item label="计划量">{{ detail.order.plan_qty }}</el-descriptions-item>
          <el-descriptions-item label="实际产出">{{ detail.order.actual_output }}</el-descriptions-item>
        </el-descriptions>
        <h4>工序</h4>
        <el-table :data="detail.steps" border size="small">
          <el-table-column prop="seq" label="序" width="60" />
          <el-table-column prop="name" label="工序" />
          <el-table-column prop="key_step" label="关键" width="70"><template #default="{ row }">{{ row.key_step ? '是' : '' }}</template></el-table-column>
        </el-table>
        <h4>报工记录</h4>
        <el-table :data="detail.reports" border size="small">
          <el-table-column prop="step_name" label="工序" />
          <el-table-column prop="input_qty" label="投入" width="90" />
          <el-table-column prop="output_qty" label="产出" width="90" />
          <el-table-column prop="loss_qty" label="损耗" width="90" />
        </el-table>
      </template>
    </el-drawer>

    <el-dialog v-model="issueVisible" title="领料发料" width="620px">
      <el-alert title="按 BOM 自动展开需求；实际发料由库存按 FEFO 自动选批" type="info" :closable="false" show-icon style="margin-bottom: 12px" />
      <el-table :data="issueRows" border size="small">
        <el-table-column prop="material_name" label="物料" min-width="140" />
        <el-table-column prop="unit" label="单位" width="70" />
        <el-table-column prop="required_qty" label="BOM 需求" width="100" align="right" />
        <el-table-column prop="available_qty" label="可用量" width="100" align="right" />
      </el-table>
      <el-form label-width="90px" style="margin-top: 14px">
        <el-form-item label="发料仓库">
          <el-select v-model="issueWarehouse" style="width: 100%">
            <el-option v-for="w in warehouses" :key="w.id" :label="w.name" :value="w.id" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer><el-button @click="issueVisible = false">取消</el-button><el-button type="primary" @click="saveIssue">确认发料</el-button></template>
    </el-dialog>

    <el-dialog v-model="reportVisible" title="工序报工" width="520px">
      <el-form label-width="90px">
        <el-form-item label="工序"><el-select v-model="reportForm.step_id" style="width: 100%"><el-option v-for="s in steps" :key="s.id" :label="`${s.seq}. ${s.name}`" :value="s.id" /></el-select></el-form-item>
        <el-form-item label="投入数量"><el-input-number v-model="reportForm.input_qty" :min="0.01" :precision="2" /></el-form-item>
        <el-form-item label="产出数量"><el-input-number v-model="reportForm.output_qty" :min="0" :precision="2" /></el-form-item>
        <el-form-item label="损耗原因"><el-input v-model="reportForm.loss_reason" /></el-form-item>
        <el-form-item label="设备"><el-input v-model="reportForm.equipment" /></el-form-item>
      </el-form>
      <template #footer><el-button @click="reportVisible = false">取消</el-button><el-button type="primary" @click="saveReport">提交</el-button></template>
    </el-dialog>
  </div>
</template>
<script setup>
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import LookupSelect from '@/components/LookupSelect.vue'
import { getWorkOrderList, createWorkOrder, changeWorkOrderStatus, issueWorkOrder, getWorkOrder, reportWorkOrder, workOrderInbound, getRequirementPreview, getWarehouseOptions, getMaterialOptions, getRecipeList } from '@/api'
import EmptyState from '@/components/EmptyState.vue'
const statuses = ['草稿','已下达','领料中','加工中','已完工待检','已入库','已关闭']
const list = ref([]); const loading = ref(false); const keyword = ref(''); const status = ref('')
const page = ref(1); const size = ref(20); const total = ref(0); const visible = ref(false)
const detailVisible = ref(false); const detail = ref(null); const reportVisible = ref(false); const steps = ref([])
const current = ref(null)
const issueVisible = ref(false); const issueRows = ref([]); const issueWarehouse = ref(null); const warehouses = ref([])
const form = reactive({ product_id: null, recipe_id: null, plan_qty: 1000, priority: '中', plan_start: '', plan_end: '', remark: '' })
const reportForm = reactive({ step_id: null, input_qty: 0, output_qty: 0, loss_reason: '', equipment: '' })
async function loadProducts() { const body = await getMaterialOptions(); return body.data || [] }
async function loadRecipes() { const body = await getRecipeList({ status: '已生效', page: 1, page_size: 100 }); return (body.data || {}).list || [] }
async function load() { loading.value = true; try { const body = await getWorkOrderList({ keyword: keyword.value, status: status.value, page: page.value, page_size: size.value }); const res = body.data || {}; list.value = res.list || []; total.value = res.total || 0 } finally { loading.value = false } }
async function save() { if (!form.product_id || !form.recipe_id) return ElMessage.warning('请填写成品与配方'); await createWorkOrder(form); ElMessage.success('已创建'); visible.value = false; load() }
async function changeStatus(row, s) { await changeWorkOrderStatus(row.id, { status: s }); ElMessage.success('已更新'); load() }
async function issue(row) {
  current.value = row
  const body = await getRequirementPreview({ recipe_id: row.recipe_id, plan_qty: row.plan_qty })
  issueRows.value = body.data || []
  if (!warehouses.value.length) warehouses.value = (await getWarehouseOptions()).data || []
  issueWarehouse.value = warehouses.value[0]?.id || null
  issueVisible.value = true
}
async function saveIssue() {
  if (!issueWarehouse.value) return ElMessage.warning('请选择发料仓库')
  await issueWorkOrder(current.value.id, { warehouse_id: issueWarehouse.value })
  ElMessage.success('发料成功'); issueVisible.value = false; load()
}
async function openDetail(row) { const body = await getWorkOrder(row.id); detail.value = body.data; detailVisible.value = true }
async function openReport(row) { current.value = row; const body = await getWorkOrder(row.id); detail.value = body.data; steps.value = detail.value.steps; reportForm.step_id = steps.value[0]?.id; reportVisible.value = true }
async function saveReport() { await reportWorkOrder(current.value.id, reportForm); ElMessage.success('报工已提交'); reportVisible.value = false; load() }
async function inbound(row) {
  const body = await getWorkOrder(row.id)
  const order = (body.data || {}).order || {}
  if (!warehouses.value.length) warehouses.value = (await getWarehouseOptions()).data || []
  const { value: warehouseId } = await ElMessageBox.prompt('请选择入库仓库 ID', '产出入库', { inputValue: String(warehouses.value[0]?.id || '') })
  const { value: qty } = await ElMessageBox.prompt('请输入入库数量', '产出入库', { inputValue: String(order.actual_output || row.actual_output || 0) })
  await workOrderInbound(row.id, { warehouse_id: Number(warehouseId), material_id: order.product_id, qty: Number(qty) })
  ElMessage.success('已入库'); load()
}
onMounted(load)
</script>
<style scoped>.toolbar { display: flex; gap: 8px; margin-bottom: 12px; } .spacer { flex: 1; } .pager { margin-top: 12px; justify-content: flex-end; } h4 { margin: 18px 0 8px; }</style>
