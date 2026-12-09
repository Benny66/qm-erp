<template>
  <div class="page">
    <van-nav-bar title="鲜果入池" left-arrow fixed placeholder @click-left="$router.back()" />
    <van-form @submit="submit">
      <van-cell-group inset title="选择池位">
        <van-field v-model="poolLabel" is-link readonly label="池位" placeholder="请选择" @click="poolPicker = true" />
      </van-cell-group>
      <van-cell-group inset title="鲜果来源">
        <van-field v-model="batchLabel" is-link readonly label="鲜果批次" placeholder="请选择" @click="batchPicker = true" />
        <van-field v-model.number="form.qty" type="number" label="投料量kg" placeholder="本次入池数量" />
      </van-cell-group>
      <van-cell-group inset title="腌渍参数">
        <van-field v-model.number="form.salt_qty" type="number" label="用盐kg" />
        <van-field v-model.number="form.salt_ratio" type="number" label="盐比%" />
        <van-field v-model.number="form.lime_qty" type="number" label="石灰kg" />
        <van-field v-model="form.expected_out_at" is-link readonly label="预计出池" placeholder="选择日期" @click="datePicker = true" />
      </van-cell-group>
      <div class="submit"><van-button block type="primary" native-type="submit" :loading="saving">确认入池</van-button></div>
    </van-form>

    <van-popup v-model:show="poolPicker" position="bottom">
      <van-picker :columns="poolColumns" @confirm="onPool" @cancel="poolPicker = false" />
    </van-popup>
    <van-popup v-model:show="batchPicker" position="bottom">
      <van-picker :columns="batchColumns" @confirm="onBatch" @cancel="batchPicker = false" />
    </van-popup>
    <van-popup v-model:show="datePicker" position="bottom">
      <van-date-picker @confirm="onDate" @cancel="datePicker = false" />
    </van-popup>
  </div>
</template>
<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { showToast } from 'vant'
import { getPoolOptions, getInventoryBatchList, createPoolBatch } from '@/api'
const pools = ref([]); const batches = ref([]); const saving = ref(false)
const poolPicker = ref(false); const batchPicker = ref(false); const datePicker = ref(false)
const form = reactive({ pool_id: null, fresh_batch_ids: [], qtys: [], salt_qty: 0, salt_ratio: 20, lime_qty: 0, expected_out_at: '' })
const poolLabel = ref(''); const batchLabel = ref('')
const poolColumns = computed(() => pools.value.map((p) => ({ text: `${p.code}（容量${p.capacity_kg}kg）`, value: p.id })))
const batchColumns = computed(() => batches.value.map((b) => ({ text: `${b.batch_no} 可用${b.available_qty}kg`, value: b.id })))
function onPool({ selectedOptions }) { form.pool_id = selectedOptions[0].value; poolLabel.value = selectedOptions[0].text; poolPicker.value = false }
function onBatch({ selectedOptions }) { form.fresh_batch_ids = [selectedOptions[0].value]; batchLabel.value = selectedOptions[0].text; batchPicker.value = false }
function onDate({ selectedValues }) { form.expected_out_at = selectedValues.join('-'); datePicker.value = false }
async function submit() {
  if (!form.pool_id) return showToast('请选择池位')
  if (!form.fresh_batch_ids.length || !form.qty) return showToast('请选择鲜果批次并填写投料量')
  form.qtys = [form.qty]
  saving.value = true
  try {
    const res = await createPoolBatch({ ...form })
    showToast(`已入池 ${res.data.serial_no}`)
    setTimeout(() => routerBack(), 600)
  } finally { saving.value = false }
}
function routerBack() { history.back() }
onMounted(async () => {
  pools.value = await getPoolOptions({})
  const res = await getInventoryBatchList({ page: 1, page_size: 100, qc_status: '合格', stock_status: '正常' })
  batches.value = (res.data || {}).list || []
})
</script>
<style scoped>.page { padding-bottom: 24px; } .submit { padding: 24px 16px; }</style>
