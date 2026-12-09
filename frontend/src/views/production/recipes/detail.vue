<template>
  <div v-loading="loading">
    <el-page-header content="配方详情" @back="$router.push('/production/recipes')" />
    <el-card v-if="data" shadow="never" class="mt">
      <el-descriptions :column="3" border>
        <el-descriptions-item label="编码">{{ data.code }}</el-descriptions-item>
        <el-descriptions-item label="名称">{{ data.name }}</el-descriptions-item>
        <el-descriptions-item label="版本">v{{ data.version }}</el-descriptions-item>
        <el-descriptions-item label="状态">{{ data.status }}</el-descriptions-item>
        <el-descriptions-item label="保密等级">{{ data.secrecy_level }}</el-descriptions-item>
        <el-descriptions-item label="标准批量">{{ data.std_batch_qty }}</el-descriptions-item>
        <el-descriptions-item label="工序模板">{{ data.template_id }}</el-descriptions-item>
        <el-descriptions-item label="创建人">{{ data.created_by }}</el-descriptions-item>
        <el-descriptions-item label="审核人">{{ data.audited_by || '-' }}</el-descriptions-item>
      </el-descriptions>
      <el-alert v-if="data.masked" class="mt" type="warning" :closable="false" title="当前账号无权查看配方明细，已脱敏" />
      <el-table v-else :data="data.items" border class="mt">
        <el-table-column prop="material_code" label="物料编码" width="130" />
        <el-table-column prop="material_name" label="物料" min-width="160" />
        <el-table-column prop="qty" label="用量" width="100" />
        <el-table-column prop="unit_name" label="单位" width="80" />
        <el-table-column prop="loss_rate" label="损耗%" width="90" />
        <el-table-column prop="key_material" label="关键物料" width="100"><template #default="{ row }">{{ row.key_material ? '是' : '否' }}</template></el-table-column>
      </el-table>
    </el-card>
  </div>
</template>
<script setup>
import { onMounted, ref } from 'vue'
import { getRecipe } from '@/api'
const id = Number(location.pathname.split('/').pop())
const data = ref(null); const loading = ref(false)
onMounted(async () => { loading.value = true; try { const body = await getRecipe(id); data.value = body.data } finally { loading.value = false } })
</script>
<style scoped>.mt { margin-top: 16px; }</style>
