<template>
  <div class="page">
    <van-nav-bar title="池位作业" left-arrow fixed placeholder @click-left="$router.back()" />
    <van-search v-model="keyword" placeholder="搜索在池批次" @search="load" />
    <van-pull-refresh v-model="refreshing" @refresh="load">
      <div class="list">
        <van-empty v-if="!loading && !list.length" description="暂无在池批次" />
        <van-cell-group v-for="b in list" :key="b.id" inset class="card">
          <van-cell :title="b.serial_no" :label="`${b.pool_code} · ${b.status} · 剩余 ${b.remaining_qty}kg`">
            <template #value><van-tag :type="b.open_abnormal ? 'danger' : 'success'">{{ b.open_abnormal ? `异常${b.open_abnormal}` : `${b.days_in_pool}天` }}</van-tag></template>
          </van-cell>
          <van-cell :title="b.source_summary" label="鲜果来源" />
          <div class="actions">
            <van-button size="small" type="primary" plain @click="openOp(b, '翻池')">翻池</van-button>
            <van-button size="small" type="primary" plain @click="openOp(b, '补盐')">补盐</van-button>
            <van-button size="small" plain @click="openOp(b, '巡池')">巡池</van-button>
            <van-button size="small" type="warning" plain @click="inspect(b)">发起质检</van-button>
            <van-button size="small" type="danger" plain @click="openAbnormal(b)">异常上报</van-button>
          </div>
        </van-cell-group>
      </div>
    </van-pull-refresh>

    <van-dialog v-model:show="show" :title="`${current?.serial_no || ''} · ${form.type}`" show-cancel-button @confirm="submit">
      <van-cell-group>
        <van-field v-model.number="form.salt_degree" type="number" label="盐度" placeholder="18-24" />
        <van-field v-model.number="form.ph" type="number" label="pH" placeholder="3.0-4.0" />
        <van-field v-model="form.remark" label="备注" type="textarea" rows="2" />
      </van-cell-group>
    </van-dialog>
    <van-dialog v-model:show="abnormalShow" :title="`${abnormalTarget?.serial_no || ''} · 异常上报`" show-cancel-button @confirm="submitAbnormal">
      <van-cell-group>
        <van-field v-model="abnormalForm.type" label="类型" placeholder="如 池液浑浊" />
        <van-field v-model="abnormalForm.description" label="描述" type="textarea" rows="2" />
        <van-field v-model="abnormalForm.disposal" label="初步处置" placeholder="如 换卤" />
      </van-cell-group>
    </van-dialog>
  </div>
</template>
<script setup>
import { onMounted, reactive, ref } from 'vue'
import { showToast } from 'vant'
import { getPoolBatchList, addPoolOperation, createPoolInspection, createPoolAbnormal } from '@/api'
const list = ref([]); const loading = ref(false); const refreshing = ref(false); const keyword = ref('')
const show = ref(false); const current = ref(null)
const form = reactive({ type: '翻池', salt_degree: 0, ph: 0, remark: '' })
const abnormalShow = ref(false); const abnormalTarget = ref(null)
const abnormalForm = reactive({ type: '池液浑浊', description: '', disposal: '' })
async function load() {
  loading.value = true
  try {
    const body = await getPoolBatchList({ status: '在池', keyword: keyword.value, page: 1, page_size: 50 })
    list.value = (body.data || {}).list || []
  } finally { loading.value = false; refreshing.value = false }
}
function openOp(b, type) { current.value = b; form.type = type; form.salt_degree = 0; form.ph = 0; form.remark = ''; show.value = true }
async function submit() {
  if (!current.value) return
  await addPoolOperation(current.value.id, { ...form })
  showToast('已登记'); show.value = false; load()
}
async function inspect(b) {
  const res = await createPoolInspection(b.id)
  showToast(`已发起 ${res.data.serial_no}`)
}
function openAbnormal(b) { abnormalTarget.value = b; abnormalForm.description = ''; abnormalForm.disposal = ''; abnormalShow.value = true }
async function submitAbnormal() {
  if (!abnormalTarget.value) return
  if (!abnormalForm.type || !abnormalForm.description) return showToast('请填写异常类型和描述')
  const res = await createPoolAbnormal(abnormalTarget.value.id, { ...abnormalForm })
  showToast(`已上报 ${res.data.serial_no}`)
  load()
}
onMounted(load)
</script>
<style scoped>.list { padding: 8px 0 24px; } .card { margin-bottom: 10px; } .actions { display: flex; gap: 8px; padding: 10px 16px; flex-wrap: wrap; }</style>
