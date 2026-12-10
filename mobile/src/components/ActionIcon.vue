<template>
  <svg v-if="name === 'purchase-create'" class="action-svg" viewBox="0 0 24 24" aria-hidden="true">
    <path d="M4 9h16l-1.5 10h-13L4 9Z" />
    <path d="M9 9V7a3 3 0 0 1 6 0v2" />
    <path d="M18 3v5M15.5 5.5h5" />
  </svg>
  <svg v-else-if="name === 'purchase-list'" class="action-svg" viewBox="0 0 24 24" aria-hidden="true">
    <path d="M6 3h12v18l-3-2-3 2-3-2-3 2V3Z" />
    <path d="M9 8h6M9 12h6M9 16h4" />
  </svg>
  <svg v-else-if="name === 'pool-work'" class="action-svg" viewBox="0 0 24 24" aria-hidden="true">
    <ellipse cx="12" cy="6.5" rx="7" ry="2.3" />
    <path d="M5 6.8c0 2.2 3.1 3.7 7 3.7s7-1.5 7-3.7" />
    <path d="M6.5 8.8 8 19c.3 1.8 2.2 2.5 4 2.5s3.7-.7 4-2.5l1.5-10.2" />
    <path d="M10 13h.01M13.5 15h.01M10.5 17h.01" />
  </svg>
  <svg v-else-if="name === 'pool-in'" class="action-svg" viewBox="0 0 24 24" aria-hidden="true">
    <path d="M12 2v7M9.5 6.5 12 9l2.5-2.5" />
    <path d="M5 11c0 2 3.1 3.5 7 3.5s7-1.5 7-3.5" />
    <path d="M6.5 13 8 20c.3 1.4 2.2 2 4 2s3.7-.6 4-2l1.5-7" />
  </svg>
  <svg v-else-if="name === 'pool-out'" class="action-svg" viewBox="0 0 24 24" aria-hidden="true">
    <path d="M12 10V3M9.5 5.5 12 3l2.5 2.5" />
    <path d="M5 11c0 2 3.1 3.5 7 3.5s7-1.5 7-3.5" />
    <path d="M6.5 13 8 20c.3 1.4 2.2 2 4 2s3.7-.6 4-2l1.5-7" />
  </svg>
  <svg v-else-if="name === 'work-report'" class="action-svg" viewBox="0 0 24 24" aria-hidden="true">
    <rect x="5" y="4" width="14" height="17" rx="2" />
    <path d="M9 4V3h6v1" />
    <path d="m8.5 11 2 2 4-4M8.5 16h7" />
  </svg>
  <svg v-else-if="name === 'create-user'" class="action-svg" viewBox="0 0 24 24" aria-hidden="true">
    <circle cx="10" cy="8" r="3.5" />
    <path d="M4 20c0-3.3 2.7-6 6-6s6 2.7 6 6" />
    <path d="M19 8v6M16 11h6" />
  </svg>
  <svg v-else-if="name === 'user-list'" class="action-svg" viewBox="0 0 24 24" aria-hidden="true">
    <circle cx="9" cy="8" r="3.2" />
    <path d="M3 20c0-3.3 2.7-6 6-6s6 2.7 6 6" />
    <path d="M16 5.5a3 3 0 0 1 0 5.8M17 14c2.3.6 4 2.7 4 5" />
  </svg>
  <svg v-else-if="name === 'mine'" class="action-svg" viewBox="0 0 24 24" aria-hidden="true">
    <circle cx="12" cy="12" r="9" />
    <circle cx="12" cy="10" r="3" />
    <path d="M6.5 19a6 6 0 0 1 11 0" />
  </svg>
  <van-icon v-else :name="fallback || 'plus'" />
</template>

<script setup>
defineProps({
  name: { type: String, default: '' },
  fallback: { type: String, default: '' },
})
</script>

<style scoped>
.action-svg {
  display: block;
  width: 25px;
  height: 25px;
  margin: 0 auto;
  fill: none;
  stroke: currentColor;
  stroke-width: 1.7;
  stroke-linecap: round;
  stroke-linejoin: round;
}
</style>
