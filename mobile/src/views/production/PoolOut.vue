<template>
  <div class="page">
    <van-nav-bar title="出池" left-arrow fixed placeholder @click-left="$router.back()" />
    <van-form @submit="submit">
      <van-cell-group inset title="选择在池批次">
        <van-field v-model="batchLabel" is-link readonly label="在池批次" placeholder="请选择" @click="batchPicker = true" />
      </van-cell-group>
      <van-cell-group inset title="出池信息">
        <van-field v-model.number="form.qty" type="number" label="出池量kg" />
        <van-field v-model="destLabel" is-link readonly label="去向" placeholder="请选择" @click="destPicker = true" />
        <van-field v-model="form.fruit_state" type="textarea" rows="2" label="果面状态" />
      </van-cell-group>
      <div v-if="current" class="hint">当前剩余 {{ current.remaining_qty }}kg，出池后剩 {{ Math.max(current.remaining_qty - (form.qty || 0), 0).toFixed(2) }}kg</div>
      <div class="submit"><van-button block type="primary" native-type="submit" :loading="saving">确认出池</van-button></div>
    </van-form>
    <van-popup v-model:show="batchPicker" position="bottom">
      <van-picker :columns="batchColumns" @confirm="onBatch" @cancel="batchPicker = false" />
    </van-popup>
    <van-popup v-model:show="destPicker" position="bottom">
      <van-picker :columns="dests" @confirm="onDest" @cancel="destPicker = false" />
    </van-popup>
  </div>
</template>
<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { showToast } from 'vant'
import { getPoolBatchList, createPoolOutbound } from '@/api'
const list = ref([]); const current = ref(null); const saving = ref(false)
const batchPicker = ref(false); const destPicker = ref(false)
const batchLabel = ref(''); const destLabel = ref('曝晒区')
const form = reactive({ qty: 0, destination: '曝晒区', fruit_state: '' })
const dests = [{ text: '曝晒区', value: '曝晒区' }, { text: '直接包装', value: '直接包装' }, { text: '其他', value: '其他' }]
const batchColumns = computed(() => list.value.map((b) => ({ text: `${b.serial_no} 剩余${b.remaining_qty}kg`, value: b.id })))
function onBatch({ selectedOptions }) { current.value = list.value.find((b) => b.id === selectedOptions[0].value); batchLabel.value = selectedOptions[0].text; form.qty = current.value.remaining_qty; batchPicker.value = false }
function onDest({ selectedOptions }) { form.destination = selectedOptions[0].value; destLabel.value = selectedOptions[0].text; destPicker.value = false }
async function submit() {
  if (!current.value) return showToast('请选择在池批次')
  if (!form.qty || form.qty > current.value.remaining_qty) return showToast('出池量应不超过剩余量')
  saving.value = true
  try {
    const res = await createPoolOutbound(current.value.id, { ...form })
    showToast(`已出池 ${res.data.serial_no}`)
    setTimeout(() => history.back(), 600)
  } finally { saving.value = false }
}
onMounted(async () => {
  const res = await getPoolBatchList({ status: '在池', page: 1, page_size: 100 })
  list.value = (res.data || {}).list || []
})
</script>
<style scoped>.page { padding-bottom: 24px; } .submit { padding: 24px 16px; } .hint { margin: 12px 16px; color: #909399; font-size: 13px; }</style>
