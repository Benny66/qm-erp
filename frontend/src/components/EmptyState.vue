<template>
  <div class="empty-state" :class="`empty-state--${size}`">
    <img v-if="src" :src="src" class="empty-art" alt="" />
    <div v-if="eyebrow" class="empty-eyebrow">{{ eyebrow }}</div>
    <div v-if="title" class="empty-title">{{ title }}</div>
    <div v-if="description" class="empty-desc">{{ description }}</div>
    <el-button
      v-if="actionText"
      class="empty-action"
      :type="actionType"
      :plain="size !== 'lg'"
      size="small"
      @click="$emit('action')"
    >
      {{ actionText }}
    </el-button>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import emptyPurchase from '@/assets/illustrations/empty-purchase.svg'
import emptySettlement from '@/assets/illustrations/empty-settlement.svg'
import emptyPool from '@/assets/illustrations/empty-pool.svg'
import emptyWorkorder from '@/assets/illustrations/empty-workorder.svg'
import emptyInspection from '@/assets/illustrations/empty-inspection.svg'
import emptyInventory from '@/assets/illustrations/empty-inventory.svg'
import emptyReport from '@/assets/illustrations/empty-report.svg'
import emptyMaster from '@/assets/illustrations/empty-master.svg'
import error403 from '@/assets/illustrations/error-403.svg'
import error404 from '@/assets/illustrations/error-404.svg'

const props = defineProps({
  illustration: { type: String, default: '' },
  title: { type: String, default: '' },
  description: { type: String, default: '' },
  eyebrow: { type: String, default: '' },
  actionText: { type: String, default: '' },
  actionType: { type: String, default: 'primary' },
  size: {
    type: String,
    default: 'md',
    validator: (v) => ['sm', 'md', 'lg'].includes(v),
  },
})

defineEmits(['action'])

const illustrations = {
  purchase: emptyPurchase,
  settlement: emptySettlement,
  pool: emptyPool,
  workorder: emptyWorkorder,
  inspection: emptyInspection,
  inventory: emptyInventory,
  report: emptyReport,
  master: emptyMaster,
  'error-403': error403,
  'error-404': error404,
}

const src = computed(() => illustrations[props.illustration] || '')
</script>

<style scoped>
.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  text-align: center;
  padding: 28px 16px;
}
.empty-art {
  width: 120px;
  height: 90px;
  object-fit: contain;
}
.empty-eyebrow {
  margin-top: 2px;
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.16em;
  color: #8aa79b;
}
.empty-title {
  margin-top: 6px;
  font-size: 14px;
  font-weight: 600;
  color: #303133;
}
.empty-desc {
  max-width: 340px;
  margin-top: 4px;
  font-size: 12px;
  line-height: 1.65;
  color: #909399;
}
.empty-action {
  margin-top: 12px;
}
.empty-state--sm {
  padding: 22px 12px;
}
.empty-state--sm .empty-art {
  width: 96px;
  height: 72px;
}
.empty-state--lg {
  padding: 36px 20px;
}
.empty-state--lg .empty-art {
  width: 220px;
  height: 165px;
}
.empty-state--lg .empty-title {
  margin-top: 8px;
  font-size: 20px;
}
.empty-state--lg .empty-desc {
  margin-top: 6px;
  font-size: 14px;
}
.empty-state--lg .empty-action {
  margin-top: 18px;
}
</style>
