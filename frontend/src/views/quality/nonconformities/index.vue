<template>
  <div>
    <el-card shadow="never">
      <div class="toolbar" data-tour="nc-actions">
        <el-select v-model="status" placeholder="全部状态" clearable style="width: 130px"><el-option v-for="s in ['待审批','已批准','已关闭']" :key="s" :label="s" :value="s" /></el-select>
        <el-button type="primary" @click="load">查询</el-button>
        <span class="hint">报废销毁 / 退回供应商需两名不同审批人</span>
      </div>
      <el-table :data="list" v-loading="loading" border data-tour="nc-table">
        <el-table-column prop="serial_no" label="处置单号" width="150" />
        <el-table-column prop="batch_no" label="批次" width="140" />
        <el-table-column prop="qty" label="数量" width="100" />
        <el-table-column prop="reason" label="原因" min-width="220" />
        <el-table-column prop="disposal" label="处置" width="110" />
        <el-table-column prop="status" label="状态" width="90" />
        <el-table-column prop="approved_by" label="审批人" width="90" />
        <el-table-column label="操作" width="120"><template #default="{ row }"><el-button v-if="row.status !== '已关闭'" v-permission="'nonconformities:approve'" size="small" type="primary" @click="approve(row)">审批</el-button></template></el-table-column>
      </el-table>
      <el-pagination class="pager" :current-page="page" :page-size="size" :total="total" layout="total, prev, pager, next" @current-change="(p) => { page = p; load() }" />
    </el-card>
  </div>
</template>
<script setup>
import { onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { getNonconformityList, approveNonconformity } from '@/api'
const list = ref([]); const loading = ref(false); const status = ref(''); const page = ref(1); const size = ref(20); const total = ref(0)
async function load() { loading.value = true; try { const body = await getNonconformityList({ status: status.value, page: page.value, page_size: size.value }); const res = body.data || {}; list.value = res.list || []; total.value = res.total || 0 } finally { loading.value = false } }
async function approve(row) {
  const { value } = await ElMessageBox.prompt('处置方式：返工/降级/报废销毁/退回供应商', '不合格处置审批', { inputValue: row.disposal })
  await approveNonconformity(row.id, { disposal: value, result: '按审批意见执行' })
  ElMessage.success('已审批'); load()
}
onMounted(load)
</script>
<style scoped>.toolbar { display: flex; gap: 8px; align-items: center; margin-bottom: 12px; } .hint { color: var(--el-text-color-secondary); font-size: 12px; } .pager { margin-top: 12px; justify-content: flex-end; }</style>
