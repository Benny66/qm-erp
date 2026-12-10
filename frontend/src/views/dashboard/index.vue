<template>
  <div v-loading="loading">
    <el-alert
      v-if="data.warnings?.length"
      type="warning"
      :closable="false"
      show-icon
      :title="`部分指标暂不可用：${data.warnings.join('、')}`"
      class="warn"
    />

    <ProcessFlow />

    <el-row :gutter="16" class="stat-row" data-tour="dash-kpis">
      <el-col :xs="12" :sm="12" :md="6">
        <el-card shadow="never" class="stat-card">
          <div class="stat-label">今日收购单</div>
          <div class="stat-value">{{ data.today_count ?? 0 }}<span class="unit">单</span></div>
        </el-card>
      </el-col>
      <el-col :xs="12" :sm="12" :md="6">
        <el-card shadow="never" class="stat-card">
          <div class="stat-label">今日收购净重</div>
          <div class="stat-value">{{ money(data.today_net_weight) }}<span class="unit">kg</span></div>
        </el-card>
      </el-col>
      <el-col :xs="12" :sm="12" :md="6">
        <el-card shadow="never" class="stat-card">
          <div class="stat-label">今日收购金额</div>
          <div class="stat-value">{{ money(data.today_amount) }}<span class="unit">元</span></div>
        </el-card>
      </el-col>
      <el-col :xs="12" :sm="12" :md="6">
        <el-card shadow="never" class="stat-card">
          <div class="stat-label">今日拒收率</div>
          <div class="stat-value">{{ Number(data.today_reject_rate || 0).toFixed(1) }}<span class="unit">%</span></div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="16">
      <el-col :xs="24" :md="14">
        <el-card shadow="never">
          <template #header>
            <div class="card-head">
              <span>本季收购</span>
              <span class="muted">{{ data.season_start }} 至 {{ data.season_end }}</span>
            </div>
          </template>
          <el-row :gutter="12">
            <el-col :span="8"><div class="mini-label">收购单</div><div class="mini-value">{{ data.season_count ?? 0 }} 单</div></el-col>
            <el-col :span="8"><div class="mini-label">净重</div><div class="mini-value">{{ money(data.season_net_weight) }} kg</div></el-col>
            <el-col :span="8"><div class="mini-label">金额</div><div class="mini-value">{{ money(data.season_amount) }} 元</div></el-col>
          </el-row>
        </el-card>
      </el-col>
      <el-col :xs="24" :md="10">
        <el-card shadow="never" data-tour="dash-todo">
          <template #header><span>待办</span></template>
          <div class="todo" @click="$router.push('/master/price')">
            <span>待审核价格表</span><b>{{ data.pending_price_count ?? 0 }}</b>
          </div>
          <div class="todo" @click="$router.push('/purchase/receipt')">
            <span>大额收购待审</span><b>{{ data.pending_large_weight_count ?? 0 }}</b>
          </div>
          <div class="todo" @click="$router.push('/purchase/settlement')">
            <span>待审核结算单</span><b>{{ data.pending_settlement_count ?? 0 }}</b>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-card shadow="never" class="block" data-tour="dash-inventory">
      <template #header>
        <div class="card-head">
          <span>库存概览</span>
          <span class="muted">过期批次 {{ data.expired_batch_count ?? 0 }} 个</span>
        </div>
      </template>
      <el-table :data="data.inventory || []" border size="small">
        <el-table-column prop="category" label="类别" width="120" />
        <el-table-column label="库存量(kg)" align="right">
          <template #default="{ row }">{{ money(row.qty) }}</template>
        </el-table-column>
        <el-table-column prop="batch_count" label="批次数" width="120" align="right" />
      </el-table>
    </el-card>

    <el-row :gutter="16" class="block">
      <el-col :xs="24" :md="12">
        <el-card shadow="never" class="placeholder">
          <div class="mini-label">在池量</div>
          <div class="placeholder-text">I-2 上线后开放</div>
        </el-card>
      </el-col>
      <el-col :xs="24" :md="12">
        <el-card shadow="never" class="placeholder">
          <div class="mini-label">订单量</div>
          <div class="placeholder-text">I-3 上线后开放</div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { getCockpit } from '@/api'
import ProcessFlow from '@/components/ProcessFlow.vue'

const loading = ref(false)
const data = ref({ inventory: [], warnings: [] })

function money(v) {
  return Number(v || 0).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
}

async function load() {
  loading.value = true
  try {
    const res = await getCockpit()
    data.value = res.data || {}
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.warn { margin-bottom: 16px; }
.stat-row { margin-bottom: 16px; }
.stat-card { margin-bottom: 16px; }
.stat-label, .mini-label { color: #909399; font-size: 13px; }
.stat-value { margin-top: 8px; font-size: 26px; font-weight: 600; color: #303133; }
.unit { margin-left: 4px; font-size: 13px; font-weight: 400; color: #909399; }
.card-head { display: flex; justify-content: space-between; align-items: center; }
.muted { color: #909399; font-size: 12px; font-weight: 400; }
.mini-value { margin-top: 6px; font-size: 18px; font-weight: 600; }
.todo { display: flex; justify-content: space-between; padding: 10px 0; border-bottom: 1px solid #f0f0f0; cursor: pointer; }
.todo:last-child { border-bottom: none; }
.todo b { color: #e6a23c; }
.block { margin-top: 16px; }
.placeholder { text-align: center; padding: 8px 0; }
.placeholder-text { margin-top: 8px; color: #c0c4cc; }
</style>
