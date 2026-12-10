import { useAppStore } from '@/stores/app'

// v-permission 指令：用户无对应权限时，从 DOM 中移除该元素（见 design D4）。
// 移除而非 v-show 隐藏 / disabled 禁用：隐藏的按钮仍可被 Tab 聚焦、仍占布局空间，
// 禁用的按钮用户无法理解为什么点不了。
//
// 用法：
//   v-permission="'users:create'"                 单个权限码
//   v-permission="['users:edit', 'users:create']"  任一满足即可
export default {
  mounted(el, binding) {
    const appStore = useAppStore()
    const value = binding.value
    const codes = Array.isArray(value) ? value : [value]
    const allowed = codes.some((code) => appStore.hasPermission(code))
    // 演示模式：所有删除类按钮下线。后端 DemoGuard 已兜底拦截 DELETE，
    // 这里移除按钮是为了不让用户点了才看到失败。
    const deleteAction =
      el.dataset.demoDelete === 'true' ||
      codes.some((code) => typeof code === 'string' && code.endsWith(':delete'))
    if ((!allowed || (appStore.demoMode && deleteAction)) && el.parentNode) {
      el.parentNode.removeChild(el)
    }
  },
}
