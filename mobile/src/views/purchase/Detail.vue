<template>
  <div class="page">
    <van-nav-bar title="收购单详情" left-arrow fixed placeholder @click-left="$router.back()" />

    <template v-if="row">
      <div class="hero">
        <div class="serial">{{ row.serial_no }}</div>
        <van-tag :type="row.status === '已入库' ? 'success' : row.status === '已拒收' ? 'danger' : 'warning'" size="medium">
          {{ row.status }}
        </van-tag>
      </div>

      <van-cell-group inset title="基本信息">
        <van-cell title="收购时间" :value="formatTime(row.purchased_at)" />
        <van-cell title="磅点" :value="row.point || '-'" />
        <van-cell title="供应商/农户" :value="row.supplier_name || '-'" />
        <van-cell title="品种/等级" :value="`${row.variety || '-'} / ${row.grade}`" />
        <van-cell title="结算方式" :value="row.settle_type" />
        <van-cell title="结算状态" :value="row.settle_status" />
      </van-cell-group>

      <van-cell-group inset title="过磅与金额">
        <van-cell title="毛重" :value="`${row.gross_weight} kg`" />
        <van-cell title="皮重" :value="`${row.tare_weight} kg`" />
        <van-cell title="扣杂" :value="`${row.impurity_weight} kg`" />
        <van-cell title="扣杂原因" :value="row.impurity_reason || '-'" />
        <van-cell title="净重" :value="`${row.net_weight} kg`" />
        <van-cell title="单价" :value="`${row.unit_price} 元`" />
        <van-cell title="金额" :value="`${row.amount} 元`" />
        <van-cell title="取价来源" :value="row.price_source || '-'" />
      </van-cell-group>

      <van-cell-group inset title="质检与入库">
        <van-cell title="验收结论" :value="row.conclusion" />
        <van-cell title="验收人" :value="row.inspector_name || '-'" />
        <van-cell title="批次号" :value="row.batch_no || '-'" />
        <van-cell v-if="row.reject_reason" title="拒收原因" :value="row.reject_reason" />
      </van-cell-group>

      <div v-if="row.price_pending_approval" class="warn">
        该单改价偏离超阈值，已标记待审批；PC 端验收需管理员放行。
      </div>
    </template>

    <van-loading v-else class="loading" />
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { getReceipt } from '@/api'

const route = useRoute()
const row = ref(null)

function formatTime(v) {
  if (!v) return '-'
  const d = new Date(v)
  if (Number.isNaN(d.getTime())) return String(v).replace('T', ' ').slice(0, 16)
  const p = (n) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}`
}

onMounted(async () => {
  const res = await getReceipt(route.params.id)
  row.value = res?.data || null
})
</script>

<style scoped>
.hero {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px 20px 4px;
}
.serial {
  font-size: 18px;
  font-weight: 600;
  color: #323233;
}
.warn {
  margin: 12px 20px;
  padding: 10px 12px;
  border-radius: 6px;
  background: #fffbe8;
  color: #ed6a0c;
  font-size: 12px;
}
.loading {
  display: block;
  margin: 80px auto;
}
</style>
