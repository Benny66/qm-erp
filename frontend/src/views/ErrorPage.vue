<template>
  <div class="error-page">
    <EmptyState
      :illustration="isForbidden ? 'error-403' : 'error-404'"
      :eyebrow="String(code)"
      :title="title"
      :description="desc"
      action-text="返回首页"
      size="lg"
      @action="goHome"
    />
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import EmptyState from '@/components/EmptyState.vue'

const router = useRouter()

const code = computed(() => router.currentRoute.value.meta.code || 404)
const isForbidden = computed(() => code.value === 403)
const title = computed(() => (isForbidden.value ? '没有访问权限' : '页面不存在'))
const desc = computed(() =>
  isForbidden.value
    ? '您没有权限访问该页面，请联系管理员分配相应权限'
    : '您访问的页面不存在或已被移除'
)

function goHome() {
  router.push('/')
}
</script>

<style scoped>
.error-page {
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
}
</style>
