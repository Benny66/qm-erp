<template>
  <div class="page">
    <van-nav-bar title="收购单" left-arrow fixed placeholder @click-left="$router.back()">
      <template #right>
        <van-icon name="plus" size="18" @click="$router.push('/purchase/create')" />
      </template>
    </van-nav-bar>

    <van-tabs v-model:active="activeStatus" sticky @change="onTabChange">
      <van-tab title="全部" name="" />
      <van-tab v-for="s in statuses" :key="s" :title="s" :name="s" />
    </van-tabs>

    <div v-if="pending" class="pending-bar" @click="syncNow">
      <van-icon name="clock-o" />
      待同步 {{ pending }} 单，点此补传
      <van-loading v-if="syncing" size="14" />
    </div>

    <van-pull-refresh v-model="refreshing" @refresh="onRefresh">
      <van-list
        v-model:loading="loading"
        :finished="finished"
        finished-text="没有更多了"
        @load="loadMore"
      >
        <div v-for="row in list" :key="row.id" class="card" @click="$router.push(`/purchase/detail/${row.id}`)">
          <div class="card-top">
            <span class="serial">{{ row.serial_no }}</span>
            <van-tag :type="tagType(row.status)">{{ row.status }}</van-tag>
          </div>
          <div class="card-main">
            <span class="supplier">{{ row.supplier_name || '-' }}</span>
            <span class="amount">{{ Number(row.amount || 0).toFixed(2) }} 元</span>
          </div>
          <div class="card-sub">
            <span>{{ row.variety }} · {{ row.grade }} · {{ row.net_weight }} kg</span>
            <span>{{ formatTime(row.purchased_at) }}</span>
          </div>
        </div>
      </van-list>
    </van-pull-refresh>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { showToast, showSuccessToast } from 'vant'
import { getReceiptList, syncReceipts } from '@/api'
import { pendingCount, flush } from '@/utils/offlineQueue'

const statuses = ['已过磅', '已入库', '已拒收', '已作废']
const activeStatus = ref('')
const list = ref([])
const loading = ref(false)
const finished = ref(false)
const refreshing = ref(false)
const page = ref(1)
const pageSize = 10
const pending = ref(pendingCount())
const syncing = ref(false)
let requestSeq = 0

async function fetchPage(reset = false) {
  const seq = ++requestSeq
  if (reset) {
    page.value = 1
    finished.value = false
    list.value = []
  }
  const res = await getReceiptList({
    page: page.value,
    page_size: pageSize,
    status: activeStatus.value || undefined,
  })
  if (seq !== requestSeq) return
  const rows = res?.data?.list || []
  list.value = reset ? rows : list.value.concat(rows)
  const total = res?.data?.total || 0
  finished.value = list.value.length >= total
  page.value += 1
}

async function loadMore() {
  try {
    await fetchPage()
  } catch (e) {
    finished.value = true
  } finally {
    loading.value = false
  }
}

async function onRefresh() {
  try {
    await fetchPage(true)
  } finally {
    refreshing.value = false
  }
}

function onTabChange() {
  list.value = []
  finished.value = false
  loading.value = true
  fetchPage(true).finally(() => {
    loading.value = false
  })
}

async function syncNow() {
  if (syncing.value) return
  syncing.value = true
  try {
    const r = await flush(syncReceipts)
    pending.value = pendingCount()
    if (r.success) showSuccessToast(`已补传 ${r.success} 单`)
    if (r.failed) showToast(`${r.failed} 单仍失败，可在详情核对`)
    if (r.success) onRefresh()
  } finally {
    syncing.value = false
  }
}

function formatTime(v) {
  if (!v) return ''
  const d = new Date(v)
  if (Number.isNaN(d.getTime())) return String(v).slice(5, 16).replace('T', ' ')
  const p = (n) => String(n).padStart(2, '0')
  return `${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}`
}

function tagType(status) {
  return { 已过磅: 'warning', 已入库: 'success', 已拒收: 'danger', 已作废: 'default' }[status] || 'default'
}
</script>

<style scoped>
.pending-bar {
  display: flex;
  align-items: center;
  gap: 6px;
  margin: 8px 16px;
  padding: 8px 12px;
  border-radius: 6px;
  background: #fffbe8;
  color: #ed6a0c;
  font-size: 12px;
}
.card {
  margin: 8px 16px;
  padding: 12px;
  border-radius: 8px;
  background: #fff;
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.04);
}
.card-top {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.serial {
  font-size: 13px;
  color: #969799;
}
.card-main {
  display: flex;
  justify-content: space-between;
  margin-top: 8px;
  font-size: 16px;
  font-weight: 600;
  color: #323233;
}
.card-sub {
  display: flex;
  justify-content: space-between;
  margin-top: 6px;
  font-size: 12px;
  color: #969799;
}
</style>
