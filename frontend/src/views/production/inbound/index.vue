<template>
  <div>
    <el-card shadow="never">
      <div class="toolbar" data-tour="inbound-filters">
        <el-select v-model="type" placeholder="全部类型" clearable style="width: 130px"><el-option label="梅坯" value="梅坯" /><el-option label="辅料包材" value="辅料包材" /></el-select>
        <el-select v-model="status" placeholder="全部状态" clearable style="width: 120px"><el-option label="草稿" value="草稿" /><el-option label="已入库" value="已入库" /></el-select>
        <el-button type="primary" @click="load">查询</el-button>
        <div class="spacer" />
        <el-button v-permission="'inbound_orders:create'" data-tour="inbound-create" type="primary" @click="visible = true">新建入库单</el-button>
      </div>
      <el-table :data="list" v-loading="loading" border data-tour="inbound-table">
        <el-table-column prop="serial_no" label="入库单号" width="160" />
        <el-table-column prop="type" label="类型" width="100" />
        <el-table-column prop="status" label="状态" width="90" />
        <el-table-column prop="source_work_order_id" label="来源工单" width="100"><template #default="{ row }">{{ row.source_work_order_id || '-' }}</template></el-table-column>
        <el-table-column prop="source_pool_batch_id" label="来源池批次" width="110"><template #default="{ row }">{{ row.source_pool_batch_id || '-' }}</template></el-table-column>
        <el-table-column prop="in_at" label="入库时间" width="170" />
        <el-table-column label="操作" width="140"><template #default="{ row }"><el-button v-if="row.status === '草稿'" v-permission="'inbound_orders:edit'" size="small" type="primary" @click="confirm(row)">确认入库</el-button></template></el-table-column>
      </el-table>
      <el-pagination class="pager" :current-page="page" :page-size="size" :total="total" layout="total, prev, pager, next" @current-change="(p) => { page = p; load() }" />
    </el-card>

    <el-dialog v-model="visible" title="新建入库单" width="680px">
      <el-form label-width="100px">
        <el-form-item label="类型"><el-select v-model="form.type"><el-option label="梅坯" value="梅坯" /><el-option label="辅料包材" value="辅料包材" /></el-select></el-form-item>
        <el-form-item label="仓库ID"><el-input-number v-model="form.warehouse_id" :min="1" /></el-form-item>
        <el-form-item label="来源工单"><el-input-number v-model="form.source_work_order_id" :min="0" placeholder="梅坯可填工单ID" /></el-form-item>
        <el-form-item label="来源池批次"><el-input-number v-model="form.source_pool_batch_id" :min="0" placeholder="可选" /></el-form-item>
        <el-divider content-position="left">明细</el-divider>
        <div v-for="(it, i) in form.items" :key="i" class="item-row">
          <el-input-number v-model="it.material_id" :min="1" placeholder="物料ID" />
          <el-input-number v-model="it.qty" :min="0.01" :precision="2" placeholder="数量" />
          <el-input-number v-model="it.bag_count" :min="0" placeholder="袋数" />
          <el-button link type="danger" @click="form.items.splice(i, 1)">删除</el-button>
        </div>
        <el-button link type="primary" @click="form.items.push({ material_id: null, qty: 0, bag_count: 0 })">+ 添加明细</el-button>
      </el-form>
      <template #footer><el-button @click="visible = false">取消</el-button><el-button type="primary" @click="save">保存草稿</el-button></template>
    </el-dialog>
  </div>
</template>
<script setup>
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { getInboundList, createInbound, confirmInbound } from '@/api'
const list = ref([]); const loading = ref(false); const type = ref(''); const status = ref(''); const page = ref(1); const size = ref(20); const total = ref(0); const visible = ref(false)
const form = reactive({ type: '梅坯', warehouse_id: 1, source_work_order_id: 0, source_pool_batch_id: 0, items: [{ material_id: null, qty: 0, bag_count: 0 }] })
async function load() { loading.value = true; try { const body = await getInboundList({ type: type.value, status: status.value, page: page.value, page_size: size.value }); const res = body.data || {}; list.value = res.list || []; total.value = res.total || 0 } finally { loading.value = false } }
async function save() { if (!form.warehouse_id || !form.items.length) return ElMessage.warning('请填写仓库与明细'); await createInbound(form); ElMessage.success('已保存草稿'); visible.value = false; load() }
async function confirm(row) { await confirmInbound(row.id); ElMessage.success('已确认入库'); load() }
onMounted(load)
</script>
<style scoped>.toolbar { display: flex; gap: 8px; margin-bottom: 12px; } .spacer { flex: 1; } .item-row { display: flex; gap: 8px; margin-bottom: 8px; } .pager { margin-top: 12px; justify-content: flex-end; }</style>
