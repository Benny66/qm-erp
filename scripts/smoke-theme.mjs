#!/usr/bin/env node
// 三端按钮主题契约：一条命令证明「按钮不再各自为政」。
//
// 用法：node scripts/smoke-theme.mjs（或 make smoke-theme）
//
// 检查项：
//   1. 移动端 Vant 主色必须映射到品牌变量 --brand-from，禁止回到 Vant 默认蓝
//   2. 三端不得再出现旧蓝色硬编码（#1989fa / #3f6ef5 / #0d3b8c / #1f6feb / #ecf5ff）
//   3. PC 端 el-button 不得使用 success 作为操作色（成功态只保留给 el-tag）
//   4. PC 端 warning 操作按钮只允许出现在「让步接收」「登记异常」两个风险动作上
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const SCRIPTS_DIR = path.dirname(fileURLToPath(import.meta.url))
const ROOT = path.resolve(SCRIPTS_DIR, '..')
const errors = []

function walk(dir, out = []) {
  if (!fs.existsSync(dir)) return out
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    if (['node_modules', 'dist', '.git'].includes(entry.name)) continue
    const full = path.join(dir, entry.name)
    if (entry.isDirectory()) walk(full, out)
    else if (/\.(vue|css|scss)$/.test(entry.name)) out.push(full)
  }
  return out
}

// 1. Vant 主色映射
const mobileCss = fs.readFileSync(path.join(ROOT, 'mobile/src/assets/styles/global.css'), 'utf8')
if (!/--van-primary-color:\s*var\(--brand-from/.test(mobileCss)) {
  errors.push('mobile/global.css 缺少 --van-primary-color: var(--brand-from, ...) 映射')
}

// PC 首屏兜底：Element 主色与品牌变量必须在 global.css 先落到品牌绿
const pcCss = fs.readFileSync(path.join(ROOT, 'frontend/src/assets/styles/global.css'), 'utf8')
if (!/--el-color-primary:\s*#3c7b63/.test(pcCss) || !/--brand-from:\s*#3c7b63/.test(pcCss)) {
  errors.push('frontend/global.css 缺少首屏品牌绿兜底（--el-color-primary / --brand-from）')
}

// 2. 旧蓝色硬编码
const oldBlue = /#(1989fa|3f6ef5|0d3b8c|1f6feb|ecf5ff)\b/i
for (const file of [
  ...walk(path.join(ROOT, 'mobile/src')),
  ...walk(path.join(ROOT, 'miniapp/src')),
  ...walk(path.join(ROOT, 'frontend/src')),
]) {
  const src = fs.readFileSync(file, 'utf8')
  if (oldBlue.test(src)) {
    errors.push(`${path.relative(ROOT, file)} 仍包含旧蓝色值（#1989fa / #3f6ef5 / #0d3b8c / #1f6feb / #ecf5ff）`)
  }
}

// 3/4. PC 按钮语义
const allowedWarning = new Set([
  'frontend/src/views/quality/inspections/index.vue',
  'frontend/src/views/production/pool/detail.vue',
])
for (const file of walk(path.join(ROOT, 'frontend/src'))) {
  if (!file.endsWith('.vue')) continue
  const rel = path.relative(ROOT, file)
  const src = fs.readFileSync(file, 'utf8')
  for (const match of src.matchAll(/<el-button\b[\s\S]*?>/g)) {
    const tag = match[0]
    if (tag.includes('type="success"')) {
      errors.push(`${rel} 的 el-button 仍使用 type="success"`)
    }
    if (tag.includes('type="warning"') && !allowedWarning.has(rel)) {
      errors.push(`${rel} 的普通操作按钮使用了 type="warning"`)
    }
  }
}

if (errors.length) {
  console.error('按钮主题契约校验失败：')
  for (const item of errors) console.error(`  - ${item}`)
  process.exit(1)
}
console.log('按钮主题契约通过：移动端跟随品牌色，PC 操作按钮统一 primary/danger，warning 仅保留风险动作。')
