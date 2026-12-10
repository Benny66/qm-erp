<template>
  <div>
    <el-card shadow="never">
      <div class="toolbar">
        <el-date-picker
          v-model="range"
          type="daterange"
          value-format="YYYY-MM-DD"
          start-placeholder="开始日期"
          end-placeholder="结束日期"
          style="width: 260px"
        />
        <el-button type="primary" :loading="loading" @click="load">查询</el-button>
        <el-button @click="quick('today')">今日</el-button>
        <el-button @click="quick('week')">近 7 天</el-button>
        <el-button @click="quick('month')">本月</el-button>
        <div class="spacer" />
        <el-button v-permission="'purchase_receipts:export'" @click="handleExport">进货查验导出</el-button>
      </div>

      <el-row :gutter="12" class="metrics">
        <el-col :span="4"><div class="metric"><div class="label">收购单数</div><div class="value">{{ summary.count }}</div></div></el-col>
        <el-col :span="4"><div class="metric"><div class="label">净重(kg)</div><div class="value">{{ fmt(summary.net_weight) }}</div></div></el-col>
        <el-col :span="4"><div class="metric"><div class="label">金额(元)</div><div class="value">{{ fmt(summary.amount) }}</div></div></el-col>
        <el-col :span="3"><div class="metric"><div class="label">均价</div><div class="value">{{ fmt(summary.avg_price) }}</div></div></el-col>
        <el-col :span="3"><div class="metric"><div class="label">拒收率</div><div class="value">{{ fmt(summary.reject_rate) }}%</div></div></el-col>
        <el-col :span="3"><div class="metric"><div class="label">扣杂率</div><div class="value">{{ fmt(summary.impurity_rate) }}%</div></div></el-col>
        <el-col :span="3"><div class="metric"><div class="label">拒收单</div><div class="value">{{ summary.reject_count }}</div></div></el-col>
      </el-row>

      <el-tabs v-model="tab">
        <el-tab-pane label="按磅点" name="point">
          <el-table :data="report.by_point" border size="small">
            <template #empty>
              <EmptyState
                illustration="report"
                size="sm"
                title="当前区间没有收购数据"
                description="换个日期区间，或确认磅点是否已开单"
              />
            </template>

            <el-table-column prop="key" label="磅点" min-width="150" />
            <el-table-column prop="count" label="单数" width="100" align="right" />
            <el-table-column prop="net_weight" label="净重(kg)" width="140" align="right" />
            <el-table-column prop="amount" label="金额(元)" width="140" align="right" />
          </el-table>
        </el-tab-pane>
        <el-tab-pane label="按品种" name="variety">
          <el-table :data="report.by_variety" border size="small">
            <template #empty>
              <EmptyState
                illustration="report"
                size="sm"
                title="当前区间没有收购数据"
                description="换个日期区间，或确认磅点是否已开单"
              />
            </template>

            <el-table-column prop="key" label="品种" min-width="150" />
            <el-table-column prop="count" label="单数" width="100" align="right" />
            <el-table-column prop="net_weight" label="净重(kg)" width="140" align="right" />
            <el-table-column prop="amount" label="金额(元)" width="140" align="right" />
          </el-table>
        </el-tab-pane>
        <el-tab-pane label="按等级" name="grade">
          <el-table :data="report.by_grade" border size="small">
            <template #empty>
              <EmptyState
                illustration="report"
                size="sm"
                title="当前区间没有收购数据"
                description="换个日期区间，或确认磅点是否已开单"
              />
            </template>

            <el-table-column prop="key" label="等级" min-width="150" />
            <el-table-column prop="count" label="单数" width="100" align="right" />
            <el-table-column prop="net_weight" label="净重(kg)" width="140" align="right" />
            <el-table-column prop="amount" label="金额(元)" width="140" align="right" />
          </el-table>
        </el-tab-pane>
      </el-tabs>
    </el-card>
  </div>
</template>

<script setup>
import { reactive, ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { saveResponseFile } from '@/utils/file'
import { getPurchaseDaily, exportInspection } from '@/api'
import EmptyState from '@/components/EmptyState.vue'

const range = ref([])
const tab = ref('point')
const loading = ref(false)
const report = reactive({ by_point: [], by_variety: [], by_grade: [] })
const summary = reactive({
  count: 0, net_weight: 0, amount: 0, avg_price: 0, reject_count: 0, reject_rate: 0, impurity_rate: 0,
})

function pad(n) {
  return String(n).padStart(2, '0')
}
function dayStr(d) {
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
}

function quick(type) {
  const today = new Date()
  if (type === 'today') {
    range.value = [dayStr(today), dayStr(today)]
  } else if (type === 'week') {
    const start = new Date(today)
    start.setDate(today.getDate() - 6)
    range.value = [dayStr(start), dayStr(today)]
  } else {
    const start = new Date(today.getFullYear(), today.getMonth(), 1)
    range.value = [dayStr(start), dayStr(today)]
  }
  load()
}

async function load() {
  if (!range.value?.length) return ElMessage.warning('请选择日期区间')
  loading.value = true
  try {
    const res = await getPurchaseDaily({ start: range.value[0], end: range.value[1] })
    const data = res?.data || {}
    Object.assign(summary, data.summary || {})
    report.by_point = data.by_point || []
    report.by_variety = data.by_variety || []
    report.by_grade = data.by_grade || []
  } finally {
    loading.value = false
  }
}

function fmt(v) {
  const n = Number(v || 0)
  return n.toLocaleString('zh-CN', { maximumFractionDigits: 2 })
}

async function handleExport() {
  if (!range.value?.length) return ElMessage.warning('请先选择日期区间')
  const res = await exportInspection({ start: range.value[0], end: range.value[1] })
  saveResponseFile(res, `进货查验记录_${range.value[0]}_${range.value[1]}.xlsx`)
}

onMounted(() => quick('today'))
</script>

<style scoped>
.toolbar { display: flex; align-items: center; gap: 8px; margin-bottom: 16px; flex-wrap: wrap; }
.spacer { flex: 1; }
.metrics { margin-bottom: 8px; }
.metric {
  border: 1px solid #ebeef5;
  border-radius: 6px;
  padding: 10px 12px;
  margin-bottom: 12px;
}
.metric .label { font-size: 12px; color: #909399; }
.metric .value { margin-top: 6px; font-size: 20px; font-weight: 600; color: #303133; }
</style>
