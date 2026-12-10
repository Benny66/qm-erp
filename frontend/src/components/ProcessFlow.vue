<template>
  <section class="process-card">
    <div class="process-head">
      <div>
        <div class="process-eyebrow">全链路</div>
        <div class="process-title">从枝头到入库，一条链路可追溯</div>
      </div>
      <div class="process-note">收购 · 入池 · 腌制 · 质检 · 入库</div>
    </div>
    <div class="process-scroll">
      <div class="process-track">
        <div v-for="stage in stages" :key="stage.key" class="process-stage">
          <div class="process-icon">
            <svg v-if="stage.key === 'purchase'" viewBox="0 0 24 24" aria-hidden="true">
              <path d="M5 9h14l-1.4 10H6.4L5 9Z" />
              <path d="M9 9V7a3 3 0 0 1 6 0v2" />
            </svg>
            <svg v-else-if="stage.key === 'pool'" viewBox="0 0 24 24" aria-hidden="true">
              <ellipse cx="12" cy="7" rx="7" ry="2.2" />
              <path d="M5 7.4c0 2.2 3.1 3.6 7 3.6s7-1.4 7-3.6" />
              <path d="M6.5 9.2 8 19c.3 1.8 2.2 2.5 4 2.5s3.7-.7 4-2.5l1.5-9.8" />
            </svg>
            <svg v-else-if="stage.key === 'turn'" viewBox="0 0 24 24" aria-hidden="true">
              <path d="M5 12a7 7 0 0 1 12-4.9L19 9" />
              <path d="M19 5v4h-4" />
              <path d="M19 12a7 7 0 0 1-12 4.9L5 15" />
              <path d="M5 19v-4h4" />
            </svg>
            <svg v-else-if="stage.key === 'qc'" viewBox="0 0 24 24" aria-hidden="true">
              <circle cx="10.5" cy="10.5" r="6.5" />
              <path d="m16 16 4.5 4.5" />
              <path d="m8 10.5 2 2 3.5-4" />
            </svg>
            <svg v-else viewBox="0 0 24 24" aria-hidden="true">
              <path d="m4 8 8-4 8 4-8 4-8-4Z" />
              <path d="M4 8v8l8 4 8-4V8" />
              <path d="M12 12v8" />
            </svg>
          </div>
          <div class="process-label">{{ stage.label }}</div>
          <div class="process-desc">{{ stage.desc }}</div>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup>
const stages = [
  { key: 'purchase', label: '果园收购', desc: '过磅 · 验收' },
  { key: 'pool', label: '鲜果入池', desc: '池位 · 盐比' },
  { key: 'turn', label: '翻池腌制', desc: '天数 · 预警' },
  { key: 'qc', label: '质量检验', desc: '判定 · 放行' },
  { key: 'inbound', label: '梅坯入库', desc: '批次 · 效期' },
]
</script>

<style scoped>
.process-card {
  margin-bottom: 16px;
  padding: 18px 20px 16px;
  border: 1px solid #e1ede7;
  border-radius: 12px;
  background:
    radial-gradient(circle at 92% 0%, rgba(200, 182, 138, 0.12), transparent 34%),
    linear-gradient(120deg, #fbfdfc 0%, #f4f9f6 100%);
}
.process-head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 18px;
}
.process-eyebrow {
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.16em;
  color: #7c9b8d;
}
.process-title {
  margin-top: 4px;
  font-size: 17px;
  font-weight: 600;
  color: #22352d;
}
.process-note {
  flex-shrink: 0;
  font-size: 12px;
  color: #8aa79b;
}
.process-scroll {
  overflow-x: auto;
  scrollbar-width: thin;
}
.process-track {
  display: flex;
  min-width: 0;
}
.process-stage {
  position: relative;
  flex: 1;
  min-width: 0;
  padding: 0 6px;
  text-align: center;
}
.process-stage:not(:last-child)::after {
  position: absolute;
  top: 24px;
  left: calc(50% + 30px);
  right: calc(-50% + 30px);
  border-top: 1px dashed #bcd6cb;
  content: '';
}
.process-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 48px;
  height: 48px;
  margin: 0 auto 8px;
  border: 1px solid #d7e8e0;
  border-radius: 16px;
  background: #fff;
  color: var(--brand-from, #3c7b63);
  box-shadow: 0 2px 8px rgba(60, 123, 99, 0.06);
}
.process-icon svg {
  width: 24px;
  height: 24px;
  fill: none;
  stroke: currentColor;
  stroke-width: 1.6;
  stroke-linecap: round;
  stroke-linejoin: round;
}
.process-label {
  font-size: 13px;
  font-weight: 600;
  color: #30463c;
}
.process-desc {
  margin-top: 3px;
  font-size: 11px;
  color: #8fa89d;
}
@media (max-width: 900px) {
  .process-note {
    display: none;
  }
  .process-icon {
    width: 42px;
    height: 42px;
    border-radius: 14px;
  }
  .process-stage:not(:last-child)::after {
    top: 21px;
    left: calc(50% + 26px);
    right: calc(-50% + 26px);
  }
  .process-label {
    font-size: 12px;
  }
  .process-desc {
    font-size: 10px;
  }
}
@media (max-width: 620px) {
  .process-track {
    flex-wrap: wrap;
  }
  .process-stage {
    flex: 0 0 50%;
    padding: 0 6px 14px;
  }
  .process-stage:not(:last-child)::after {
    display: none;
  }
}
</style>
