<template>
  <div v-loading="loading">
    <el-page-header content="在池批次详情" @back="$router.push('/production/pool')" />
    <el-card v-if="detail" shadow="never" class="mt">
      <el-descriptions :column="3" border>
        <el-descriptions-item label="在池批次">{{ detail.batch.serial_no }}</el-descriptions-item>
        <el-descriptions-item label="池位">{{ detail.pool.code }}</el-descriptions-item>
        <el-descriptions-item label="状态"><el-tag>{{ detail.batch.status }}</el-tag></el-descriptions-item>
        <el-descriptions-item label="入池量">{{ detail.batch.input_qty }} kg</el-descriptions-item>
        <el-descriptions-item label="剩余量">{{ detail.batch.remaining_qty }} kg</el-descriptions-item>
        <el-descriptions-item label="盐比">{{ detail.batch.salt_ratio }}%</el-descriptions-item>
        <el-descriptions-item label="入池时间">{{ detail.batch.in_at }}</el-descriptions-item>
        <el-descriptions-item label="预计出池">{{ detail.batch.expected_out_at || '-' }}</el-descriptions-item>
        <el-descriptions-item label="追溯来源">
          <el-tag v-for="s in detail.sources" :key="s.id" class="mr">{{ s.fresh_batch_no }} {{ s.qty }}kg</el-tag>
        </el-descriptions-item>
      </el-descriptions>
      <div class="actions">
        <el-button v-permission="'pools:edit'" type="primary" @click="opVisible = true">登记作业</el-button>
        <el-button v-permission="'qc_inspections:create'" @click="doInspection">发起质检</el-button>
        <el-button v-permission="'pools:edit'" type="warning" @click="abnormalVisible = true">登记异常</el-button>
        <el-button v-permission="'pools:edit'" type="danger" :disabled="detail.batch.status !== '在池'" @click="outVisible = true">出池</el-button>
      </div>
      <el-tabs>
        <el-tab-pane label="作业记录">
          <el-table :data="detail.operations" border>
            <el-table-column prop="type" label="类型" width="100" />
            <el-table-column prop="operated_at" label="时间" width="170" />
            <el-table-column prop="salt_degree" label="盐度" width="80" />
            <el-table-column prop="ph" label="pH" width="70" />
            <el-table-column prop="abnormal" label="异常" width="80"><template #default="{ row }"><el-tag v-if="row.abnormal" type="danger" size="small">异常</el-tag><span v-else>正常</span></template></el-table-column>
            <el-table-column prop="reviewer_id" label="复核人" width="90"><template #default="{ row }">{{ row.reviewer_id || '-' }}</template></el-table-column>
            <el-table-column prop="remark" label="备注" min-width="180" />
            <el-table-column label="操作" width="90"><template #default="{ row }"><el-button v-if="!row.reviewer_id" v-permission="'pools:approve'" size="small" @click="review(row)">复核</el-button></template></el-table-column>
          </el-table>
        </el-tab-pane>
        <el-tab-pane label="异常单">
          <el-table :data="detail.abnormals" border>
            <el-table-column prop="serial_no" label="单号" width="150" />
            <el-table-column prop="type" label="类型" width="100" />
            <el-table-column prop="description" label="描述" min-width="220" />
            <el-table-column prop="disposal" label="处置" width="110" />
            <el-table-column prop="status" label="状态" width="90" />
            <el-table-column label="操作" width="110"><template #default="{ row }"><el-button v-if="row.status === '待处置'" v-permission="'pools:approve'" size="small" type="primary" @click="approveAbnormal(row)">审批关闭</el-button></template></el-table-column>
          </el-table>
        </el-tab-pane>
        <el-tab-pane label="出池记录">
          <el-table :data="detail.outbounds" border>
            <el-table-column prop="serial_no" label="单号" width="150" />
            <el-table-column prop="out_at" label="出池时间" width="170" />
            <el-table-column prop="qty" label="数量" width="100" />
            <el-table-column prop="destination" label="去向" width="110" />
            <el-table-column prop="fruit_state" label="果面状态" min-width="160" />
          </el-table>
        </el-tab-pane>
      </el-tabs>
    </el-card>

    <el-dialog v-model="opVisible" title="登记池内作业" width="480px">
      <el-form label-width="90px">
        <el-form-item label="作业类型"><el-select v-model="opForm.type"><el-option v-for="t in ['翻池','补盐','巡池','清洗消毒']" :key="t" :label="t" :value="t" /></el-select></el-form-item>
        <el-form-item label="盐度"><el-input-number v-model="opForm.salt_degree" :precision="2" :min="0" /></el-form-item>
        <el-form-item label="pH"><el-input-number v-model="opForm.ph" :precision="2" :min="0" :max="14" /></el-form-item>
        <el-form-item label="备注"><el-input v-model="opForm.remark" type="textarea" /></el-form-item>
      </el-form>
      <template #footer><el-button @click="opVisible = false">取消</el-button><el-button type="primary" @click="saveOp">保存</el-button></template>
    </el-dialog>

    <el-dialog v-model="abnormalVisible" title="登记异常" width="480px">
      <el-form label-width="90px">
        <el-form-item label="类型"><el-input v-model="abnForm.type" /></el-form-item>
        <el-form-item label="描述"><el-input v-model="abnForm.description" type="textarea" /></el-form-item>
        <el-form-item label="初步处置"><el-input v-model="abnForm.disposal" /></el-form-item>
      </el-form>
      <template #footer><el-button @click="abnormalVisible = false">取消</el-button><el-button type="primary" @click="saveAbnormal">提交</el-button></template>
    </el-dialog>

    <el-dialog v-model="outVisible" title="出池" width="520px">
      <el-form label-width="100px">
        <el-form-item label="出池数量"><el-input-number v-model="outForm.qty" :min="0.01" :max="detail?.batch.remaining_qty" :precision="2" /></el-form-item>
        <el-form-item label="去向"><el-select v-model="outForm.destination"><el-option label="曝晒区" value="曝晒区" /><el-option label="直接包装" value="直接包装" /><el-option label="其他" value="其他" /></el-select></el-form-item>
        <el-form-item label="果面状态"><el-input v-model="outForm.fruit_state" /></el-form-item>
        <el-form-item label="盐度"><el-input-number v-model="outForm.salt_degree" :precision="2" :min="0" /></el-form-item>
        <el-form-item label="转梅坯仓库"><LookupSelect v-model="outForm.warehouse_id" :load="loadWarehouses" placeholder="不转库可留空" /></el-form-item>
        <el-form-item label="梅坯物料"><LookupSelect v-model="outForm.material_id" :load="loadMaterials" placeholder="不转库可留空" /></el-form-item>
      </el-form>
      <template #footer><el-button @click="outVisible = false">取消</el-button><el-button type="primary" @click="saveOut">确认出池</el-button></template>
    </el-dialog>
  </div>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import LookupSelect from '@/components/LookupSelect.vue'
import { getPoolBatch, addPoolOperation, reviewPoolOperation, createPoolAbnormal, approvePoolAbnormal, createPoolOutbound, createPoolInspection, getWarehouseOptions, getMaterialOptions } from '@/api'

const id = Number(location.pathname.split('/').pop())
const detail = ref(null)
const loading = ref(false)
const opVisible = ref(false)
const abnormalVisible = ref(false)
const outVisible = ref(false)
const opForm = reactive({ type: '翻池', salt_degree: 0, ph: 0, remark: '' })
const abnForm = reactive({ type: '池液异常', description: '', disposal: '' })
const outForm = reactive({ qty: 0, destination: '曝晒区', fruit_state: '', salt_degree: 0, warehouse_id: 0, material_id: 0 })
async function loadWarehouses() { const body = await getWarehouseOptions(); return body.data || [] }
async function loadMaterials() { const body = await getMaterialOptions(); return body.data || [] }
async function load() {
  loading.value = true
  try { const body = await getPoolBatch(id); detail.value = body.data } finally { loading.value = false }
}
async function saveOp() { await addPoolOperation(id, opForm); ElMessage.success('已登记'); opVisible.value = false; load() }
async function review(row) { await reviewPoolOperation(row.id); ElMessage.success('已复核'); load() }
async function saveAbnormal() { await createPoolAbnormal(id, abnForm); ElMessage.success('已提交'); abnormalVisible.value = false; load() }
async function approveAbnormal(row) {
  const { value } = await ElMessageBox.prompt('处置结果', '审批关闭')
  await approvePoolAbnormal(row.id, { result: value })
  ElMessage.success('已关闭'); load()
}
async function saveOut() { await createPoolOutbound(id, outForm); ElMessage.success('出池成功'); outVisible.value = false; load() }
async function doInspection() { const body = await createPoolInspection(id); ElMessage.success(`已发起检验 ${body.data.serial_no}`); load() }
onMounted(load)
</script>
<style scoped>.mt { margin-top: 16px; } .actions { margin: 16px 0; display: flex; gap: 8px; } .mr { margin-right: 6px; }</style>
