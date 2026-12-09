<template>
  <div>
    <el-card shadow="never">
      <div class="toolbar">
        <el-select v-model="status" placeholder="全部状态" clearable style="width: 140px" @change="load">
          <el-option label="待处置" value="待处置" /><el-option label="已关闭" value="已关闭" />
        </el-select>
        <el-button type="primary" @click="load">查询</el-button>
      </div>
      <el-table :data="list" v-loading="loading" border>
        <el-table-column prop="serial_no" label="异常单号" width="150" />
        <el-table-column prop="pool_code" label="池位" width="90" />
        <el-table-column prop="batch_no" label="在池批次" width="150" />
        <el-table-column prop="type" label="类型" width="120" />
        <el-table-column prop="description" label="描述" min-width="220" show-overflow-tooltip />
        <el-table-column prop="disposal" label="初步处置" width="130" />
        <el-table-column prop="status" label="状态" width="90" />
        <el-table-column prop="found_at" label="发现时间" width="170" />
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="{ row }"><el-button size="small" @click="$router.push(`/production/pool/${row.pool_batch_id}`)">查看批次</el-button></template>
        </el-table-column>
      </el-table>
      <el-pagination class="pager" :current-page="page" :page-size="size" :total="total" layout="total, prev, pager, next" @current-change="(p) => { page = p; load() }" />
    </el-card>
  </div>
</template>
<script setup>
import { onMounted, ref } from 'vue'
import { getPoolAbnormals } from '@/api'
const list = ref([]); const loading = ref(false); const status = ref(''); const page = ref(1); const size = ref(20); const total = ref(0)
async function load() {
  loading.value = true
  try {
    const body = await getPoolAbnormals({ status: status.value, page: page.value, page_size: size.value })
    const res = body.data || {}
    list.value = res.list || []; total.value = res.total || 0
  } finally { loading.value = false }
}
onMounted(load)
</script>
<style scoped>.toolbar { display: flex; gap: 8px; margin-bottom: 12px; } .pager { margin-top: 12px; justify-content: flex-end; }</style>
