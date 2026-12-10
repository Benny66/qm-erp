<template>
  <div class="page create-page">
    <van-nav-bar title="收购开单" left-arrow fixed placeholder @click-left="$router.back()" />

    <div class="step-head">
      <span class="step-no">1</span>
      <span>交付方与品类</span>
    </div>
    <van-cell-group inset>
      <van-field
        v-model="supplierName"
        label="供应商/农户"
        placeholder="请选择"
        readonly
        is-link
        required
        @click="openPicker('supplier')"
      />
      <van-field
        v-model="materialName"
        label="鲜果品种"
        placeholder="请选择"
        readonly
        is-link
        required
        @click="openPicker('material')"
      />
      <van-field label="等级" required>
        <template #input>
          <van-radio-group v-model="form.grade" direction="horizontal">
            <van-radio v-for="g in grades" :key="g" :name="g">{{ g }}</van-radio>
          </van-radio-group>
        </template>
      </van-field>
      <van-field v-model="form.point" label="磅点" placeholder="如 高埔磅点" required />
    </van-cell-group>

    <div class="step-head">
      <span class="step-no">2</span>
      <span>过磅</span>
    </div>
    <van-cell-group inset>
      <van-field
        v-model.number="form.gross_weight"
        label="毛重(kg)"
        type="number"
        inputmode="decimal"
        placeholder="0.00"
        required
      />
      <van-field
        v-model.number="form.tare_weight"
        label="皮重(kg)"
        type="number"
        inputmode="decimal"
        placeholder="0.00"
      />
      <van-field
        v-model.number="form.impurity_weight"
        label="扣杂(kg)"
        type="number"
        inputmode="decimal"
        placeholder="0.00"
      />
      <van-field
        v-if="Number(form.impurity_weight) > 0"
        v-model="form.impurity_reason"
        label="扣杂原因"
        placeholder="必填，如 枝叶/泥块"
        required
      />
      <van-cell title="净重" :value="`${netWeight.toFixed(2)} kg`" />
    </van-cell-group>

    <div class="step-head">
      <span class="step-no">3</span>
      <span>价格与结算</span>
    </div>
    <van-cell-group inset>
      <van-cell title="系统价" :value="quoteText" />
      <van-field
        v-model.number="form.unit_price"
        label="成交单价"
        type="number"
        inputmode="decimal"
        placeholder="留空则按系统价"
      />
      <van-field
        v-if="deviation > 10"
        v-model="form.price_reason"
        label="改价原因"
        placeholder="偏离超 10%，必填并待主管审批"
        required
      />
      <van-cell title="预估金额" :value="`${amount.toFixed(2)} 元`" />
      <van-field label="结算方式" required>
        <template #input>
          <van-radio-group v-model="form.settle_type" direction="horizontal">
            <van-radio v-for="s in settleTypes" :key="s" :name="s">{{ s }}</van-radio>
          </van-radio-group>
        </template>
      </van-field>
    </van-cell-group>

    <div v-if="pending" class="offline-tip">
      <van-icon name="clock-o" /> 当前有 {{ pending }} 单待同步，联网后可在列表页补传
    </div>

    <div class="submit">
      <van-button type="primary" block round :loading="submitting" @click="handleSubmit">
        确认开单
      </van-button>
    </div>

    <van-popup v-model:show="pickerVisible" position="bottom" round>
      <van-picker
        :columns="pickerColumns"
        :title="pickerTitle"
        @cancel="pickerVisible = false"
        @confirm="onPickerConfirm"
      />
    </van-popup>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { showToast, showSuccessToast } from 'vant'
import {
  getSupplierOptions, getMaterialOptions, quotePrice, createReceipt, syncReceipts,
} from '@/api'
import { enqueue, pendingCount, flush, newClientUUID } from '@/utils/offlineQueue'

const router = useRouter()
const grades = ['特级', '一级', '二级', '统果']
const settleTypes = ['现款', '合作社代结', '账期']

const form = reactive({
  supplier_id: null,
  material_id: null,
  grade: '一级',
  point: '',
  gross_weight: '',
  tare_weight: 0,
  impurity_weight: 0,
  impurity_reason: '',
  unit_price: '',
  price_reason: '',
  settle_type: '现款',
})

const suppliers = ref([])
const materials = ref([])
const supplierName = ref('')
const materialName = ref('')
const materialVariety = ref('')
const systemPrice = ref(null)
const pending = ref(pendingCount())
const submitting = ref(false)

const pickerVisible = ref(false)
const pickerType = ref('supplier')
const pickerTitle = computed(() => (pickerType.value === 'supplier' ? '选择供应商/农户' : '选择鲜果品种'))
const pickerColumns = computed(() =>
  (pickerType.value === 'supplier' ? suppliers.value : materials.value).map((x) => ({ text: x.name, value: x.id }))
)

const netWeight = computed(() => {
  const gross = Number(form.gross_weight || 0)
  const tare = Number(form.tare_weight || 0)
  const impurity = Number(form.impurity_weight || 0)
  const net = gross - tare - impurity
  return net > 0 ? net : 0
})

const amount = computed(() => {
  const price = Number(form.unit_price || systemPrice.value || 0)
  return netWeight.value * price
})

const deviation = computed(() => {
  if (!systemPrice.value || !form.unit_price) return 0
  return Math.abs((Number(form.unit_price) - Number(systemPrice.value)) / Number(systemPrice.value)) * 100
})

const quoteText = computed(() => (systemPrice.value == null ? '未配置价格' : `${systemPrice.value} 元/kg`))

onMounted(async () => {
  const [s, m] = await Promise.all([
    getSupplierOptions(),
    getMaterialOptions({ category: '鲜果' }),
  ])
  suppliers.value = Array.isArray(s?.data) ? s.data : s?.data?.list || []
  materials.value = Array.isArray(m?.data) ? m.data : m?.data?.list || []
})

function openPicker(type) {
  pickerType.value = type
  pickerVisible.value = true
}

async function onPickerConfirm({ selectedOptions }) {
  const hit = selectedOptions?.[0]
  pickerVisible.value = false
  if (!hit) return
  if (pickerType.value === 'supplier') {
    form.supplier_id = hit.value
    supplierName.value = hit.text
  } else {
    form.material_id = hit.value
    materialName.value = hit.text
    materialVariety.value = materials.value.find((x) => x.id === hit.value)?.variety || hit.text
    await loadQuote()
  }
}

async function loadQuote() {
  if (!materialVariety.value) return
  try {
    const res = await quotePrice({ variety: materialVariety.value, grade: form.grade })
    systemPrice.value = res?.data?.unit_price ?? null
  } catch (e) {
    systemPrice.value = null
  }
}

function validate() {
  if (!form.supplier_id) return '请选择供应商/农户'
  if (!form.material_id) return '请选择鲜果品种'
  if (!form.point) return '请填写磅点'
  if (!(Number(form.gross_weight) > 0)) return '毛重必须大于 0'
  if (netWeight.value <= 0) return '净重必须大于 0，请检查皮重与扣杂'
  if (Number(form.impurity_weight) > 0 && !form.impurity_reason) return '有扣杂必须填写原因'
  if (deviation.value > 10 && !form.price_reason) return '改价偏离超 10%，请填写原因'
  if (!form.settle_type) return '请选择结算方式'
  return ''
}

async function handleSubmit() {
  const error = validate()
  if (error) return showToast(error)

  const payload = {
    // 先落幂等键：即使请求超时但服务端已写入，重试也不会重复开单。
    client_uuid: newClientUUID(),
    supplier_id: form.supplier_id,
    material_id: form.material_id,
    variety: materialVariety.value,
    grade: form.grade,
    point: form.point,
    gross_weight: Number(form.gross_weight),
    tare_weight: Number(form.tare_weight || 0),
    impurity_weight: Number(form.impurity_weight || 0),
    impurity_reason: form.impurity_reason,
    unit_price: form.unit_price === '' ? undefined : Number(form.unit_price),
    price_reason: form.price_reason,
    settle_type: form.settle_type,
    purchased_at: new Date().toISOString(),
  }

  submitting.value = true
  try {
    const res = await createReceipt(payload)
    showSuccessToast(`开单成功 ${res?.data?.serial_no || ''}`)
    router.replace('/purchase/list')
  } catch (e) {
    // 只有网络类错误才进离线队列；业务校验失败必须当场改
    if (!e?.response) {
      enqueue(payload)
      pending.value = pendingCount()
      showToast('网络不可用，已存入待同步队列')
      router.replace('/purchase/list')
    }
  } finally {
    submitting.value = false
  }
}

// 页面激活时可顺手补传（不阻塞开单）
flush(syncReceipts).then((r) => {
  if (r.success) pending.value = pendingCount()
})
</script>

<style scoped>
.create-page {
  padding-bottom: 90px;
}
.step-head {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 16px 20px 8px;
  font-size: 14px;
  font-weight: 600;
  color: #323233;
}
.step-no {
  width: 20px;
  height: 20px;
  border-radius: 50%;
  background: var(--brand-from, #3c7b63);
  color: #fff;
  font-size: 12px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}
.submit {
  margin: 24px 20px;
}
.offline-tip {
  margin: 12px 20px 0;
  padding: 8px 12px;
  border-radius: 6px;
  background: #fffbe8;
  color: #ed6a0c;
  font-size: 12px;
}
</style>
