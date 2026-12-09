<template>
  <div class="page">
    <van-nav-bar title="工序报工" left-arrow fixed placeholder @click-left="$router.back()" />
    <van-pull-refresh v-model="refreshing" @refresh="load">
      <div class="list">
        <van-empty v-if="!loading && !list.length" description="暂无待报工工单" />
        <van-cell-group v-for="o in list" :key="o.id" inset class="card">
          <van-cell :title="o.serial_no" :label="`计划 ${o.plan_qty}kg · 已产出 ${o.actual_output}kg`">
            <template #value><van-tag type="primary">{{ o.status }}</van-tag></template>
          </van-cell>
          <div class="actions"><van-button size="small" type="primary" @click="open(o)">报工</van-button></div>
        </van-cell-group>
      </div>
    </van-pull-refresh>

    <van-popup v-model:show="show" position="bottom" round>
      <div class="sheet">
        <h3>{{ current?.serial_no }} 报工</h3>
        <van-cell-group inset>
          <van-field label="工序" readonly is-link :model-value="stepName" @click="showSteps = true" />
          <van-field v-model.number="form.input_qty" type="number" label="投入量" />
          <van-field v-model.number="form.output_qty" type="number" label="产出量" />
          <van-field v-model="form.loss_reason" label="损耗原因" />
          <van-field v-model="form.equipment" label="设备" />
        </van-cell-group>
        <div class="sheet-actions"><van-button block type="primary" @click="submit">提交报工</van-button></div>
      </div>
    </van-popup>
    <van-action-sheet v-model:show="showSteps" :actions="stepActions" @select="pickStep" />
  </div>
</template>
<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { showToast } from 'vant'
import { getWorkOrderList, getWorkOrder, reportWorkOrder } from '@/api'
const list = ref([]); const loading = ref(false); const refreshing = ref(false)
const show = ref(false); const showSteps = ref(false); const current = ref(null); const steps = ref([])
const form = reactive({ step_id: null, input_qty: 0, output_qty: 0, loss_reason: '', equipment: '' })
const stepName = computed(() => steps.value.find((s) => s.id === form.step_id).name || '请选择')
const stepActions = computed(() => steps.value.map((s) => ({ name: s.name, id: s.id })))
async function load() {
  loading.value = true
  try {
    const [a, b] = await Promise.all([
      getWorkOrderList({ status: '领料中', page: 1, page_size: 50 }),
      getWorkOrderList({ status: '加工中', page: 1, page_size: 50 }),
    ])
    list.value = [...((a.data || {}).list || []), ...((b.data || {}).list || [])]
  } finally { loading.value = false; refreshing.value = false }
}
async function open(o) { current.value = o; const d = await getWorkOrder(o.id); steps.value = (d.data || {}).steps || []; form.step_id = steps.value[0]?.id; show.value = true }
function pickStep(a) { form.step_id = a.id; showSteps.value = false }
async function submit() {
  if (!form.step_id || form.input_qty <= 0) return showToast('请选择工序并填写投入量')
  await reportWorkOrder(current.value.id, form)
  showToast('已提交'); show.value = false; load()
}
onMounted(load)
</script>
<style scoped>.list { padding: 8px 0 24px; } .card { margin-bottom: 10px; } .actions { padding: 10px 16px; } .sheet { padding: 16px 0 24px; } .sheet h3 { text-align: center; margin-bottom: 12px; } .sheet-actions { padding: 16px; }</style>
