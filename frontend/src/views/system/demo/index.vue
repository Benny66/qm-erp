<template>
  <div v-loading="loading">
    <el-card shadow="never" class="demo-card">
      <template #header>
        <div class="card-head">
          <span>演示配置</span>
          <el-tag :type="enabled ? 'warning' : 'info'" size="small">
            {{ enabled ? '演示模式已开启' : '演示模式已关闭' }}
          </el-tag>
        </div>
      </template>

      <el-alert
        type="info"
        :closable="false"
        show-icon
        title="用于客户演示与培训环境"
        description="开启后，系统只允许新增、修改、查看；所有删除接口会被后端拦截，管理员密码也不能修改。关闭后恢复正常写入。"
        class="tip"
      />

      <div class="switch-row">
        <div>
          <div class="switch-title">演示模式</div>
          <p class="switch-desc">
            开关立即生效。已打开的业务页面会提示当前处于演示模式，删除按钮自动隐藏。
          </p>
        </div>
        <el-switch
          v-model="enabled"
          size="large"
          inline-prompt
          active-text="开"
          inactive-text="关"
          :disabled="saving"
        />
      </div>

      <div class="effect">
        <div class="effect-title">开启后的行为</div>
        <ul>
          <li>新增、修改、查看、导出保持可用；</li>
          <li>所有删除请求返回「演示模式已开启」，不会真正删除数据；</li>
          <li>管理员本人改密、超管重置管理员密码都会被拒绝；</li>
          <li>普通业务账号的密码不受影响，可正常演示改密流程。</li>
        </ul>
      </div>

      <div class="actions">
        <el-button @click="load">刷新</el-button>
        <el-button
          v-permission="'demo_config:edit'"
          type="primary"
          :loading="saving"
          @click="save"
        >
          保存配置
        </el-button>
      </div>
    </el-card>
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { getDemoConfig, setDemoConfig } from '@/api'
import { useAppStore } from '@/stores/app'

const appStore = useAppStore()
const loading = ref(false)
const saving = ref(false)
const enabled = ref(false)

async function load() {
  loading.value = true
  try {
    const res = await getDemoConfig()
    enabled.value = !!res.data?.enabled
  } finally {
    loading.value = false
  }
}

async function save() {
  saving.value = true
  try {
    const res = await setDemoConfig({ enabled: enabled.value })
    const next = !!res.data?.enabled
    appStore.setDemoMode(next)
    ElMessage.success(next ? '演示模式已开启' : '演示模式已关闭')
    // 删除按钮是在组件 mounted 时按演示状态移除的，刷新一次让全站立即按新状态重绘。
    window.setTimeout(() => window.location.reload(), 500)
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.demo-card {
  max-width: 820px;
}
.card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}
.tip {
  margin-bottom: 20px;
}
.switch-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 24px;
  padding: 18px 20px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 10px;
  background: var(--el-fill-color-lighter);
}
.switch-title {
  font-size: 16px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}
.switch-desc {
  margin: 6px 0 0;
  font-size: 13px;
  line-height: 1.7;
  color: var(--el-text-color-secondary);
}
.effect {
  margin-top: 20px;
  padding: 4px 2px;
}
.effect-title {
  margin-bottom: 8px;
  font-size: 14px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}
.effect ul {
  margin: 0;
  padding-left: 20px;
  color: var(--el-text-color-regular);
  font-size: 13px;
  line-height: 2;
}
.actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  margin-top: 22px;
}
</style>
