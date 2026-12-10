<template>
  <div>
    <el-card shadow="never">
      <div class="toolbar" data-tour="qc-filters">
        <el-select v-model="status" placeholder="全部状态" clearable style="width: 120px"><el-option v-for="s in ['待检','检验中','合格','不合格','让步接收']" :key="s" :label="s" :value="s" /></el-select>
        <el-select v-model="type" placeholder="检验类型" clearable style="width: 130px"><el-option v-for="t in ['原料辅料','过程检验']" :key="t" :label="t" :value="t" /></el-select>
        <el-input v-model="keyword" placeholder="单号/来源/批次" clearable style="width: 180px" @keyup.enter="load" />
        <el-button type="primary" @click="load">查询</el-button>
      </div>
      <el-table :data="list" v-loading="loading" border data-tour="qc-table">
        <template #empty>
          <EmptyState
            illustration="inspection"
            size="sm"
            title="暂无检验单"
            description="收购验收或生产报工后，系统会自动生成待检任务"
          />
        </template>
        <el-table-column prop="serial_no" label="检验单号" width="160" />
        <el-table-column prop="type" label="类型" width="100" />
        <el-table-column prop="source_no" label="来源单据" width="150" />
        <el-table-column prop="batch_no" label="批次" width="140" />
        <el-table-column prop="status" label="状态" width="90" />
        <el-table-column prop="conclusion" label="结论" width="90" />
        <el-table-column label="操作" width="100"><template #default="{ row }"><el-button size="small" @click="open(row)">检验</el-button></template></el-table-column>
      </el-table>
      <el-pagination class="pager" :current-page="page" :page-size="size" :total="total" layout="total, prev, pager, next" @current-change="(p) => { page = p; load() }" />
    </el-card>

    <el-dialog v-model="visible" :title="`检验单 ${detail?.inspection.serial_no || ''}`" width="760px">
      <template v-if="detail">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="来源">{{ detail.inspection.source_no }}</el-descriptions-item>
          <el-descriptions-item label="批次">{{ detail.inspection.batch_no || '-' }}</el-descriptions-item>
          <el-descriptions-item label="状态">{{ detail.inspection.status }}</el-descriptions-item>
          <el-descriptions-item label="方案版本">v{{ detail.inspection.scheme_version }}</el-descriptions-item>
        </el-descriptions>
        <el-table :data="detail.values" border class="mt">
          <el-table-column prop="item_name" label="检验项目" min-width="150" />
          <el-table-column label="实测值" width="180"><template #default="{ row }"><el-input v-model="row.measured_value" :disabled="!editable" placeholder="填写实测值" /></template></el-table-column>
          <el-table-column prop="conclusion" label="判定" width="100" />
        </el-table>
      </template>
      <template #footer>
        <el-button @click="visible = false">关闭</el-button>
        <el-button v-if="editable" type="primary" @click="save">保存</el-button>
        <el-button v-if="editable" type="primary" @click="complete">提交判定</el-button>
        <el-button v-if="detail && ['合格','不合格'].includes(detail.inspection.status)" v-permission="'qc_inspections:approve'" type="primary" @click="approve(false)">复核</el-button>
        <el-button v-if="detail && detail.inspection.status === '不合格'" v-permission="'qc_inspections:approve'" type="warning" @click="approve(true)">让步接收</el-button>
      </template>
    </el-dialog>
  </div>
</template>
<script setup>
import { computed, onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { getInspectionList, getInspection, saveInspection, completeInspection, approveInspection } from '@/api'
import EmptyState from '@/components/EmptyState.vue'
const list = ref([]); const loading = ref(false); const status = ref(''); const type = ref(''); const keyword = ref(''); const page = ref(1); const size = ref(20); const total = ref(0)
const visible = ref(false); const detail = ref(null)
const editable = computed(() => detail.value && ['待检','检验中'].includes(detail.value.inspection.status))
async function load() { loading.value = true; try { const body = await getInspectionList({ status: status.value, type: type.value, keyword: keyword.value, page: page.value, page_size: size.value }); const res = body.data || {}; list.value = res.list || []; total.value = res.total || 0 } finally { loading.value = false } }
async function open(row) { const body = await getInspection(row.id); detail.value = body.data; visible.value = true }
async function save() { await saveInspection(detail.value.inspection.id, { values: detail.value.values.map((v) => ({ item_id: v.item_id, measured_value: v.measured_value, remark: v.remark })) }); ElMessage.success('已保存'); const body = await getInspection(detail.value.inspection.id); detail.value = body.data }
async function complete() { await completeInspection(detail.value.inspection.id); ElMessage.success('已判定'); const body = await getInspection(detail.value.inspection.id); detail.value = body.data; load() }
async function approve(concession) { await approveInspection(detail.value.inspection.id, { concession }); ElMessage.success('已复核'); const body = await getInspection(detail.value.inspection.id); detail.value = body.data; load() }
onMounted(load)
</script>
<style scoped>.toolbar { display: flex; gap: 8px; margin-bottom: 12px; } .pager { margin-top: 12px; justify-content: flex-end; } .mt { margin-top: 12px; }</style>
