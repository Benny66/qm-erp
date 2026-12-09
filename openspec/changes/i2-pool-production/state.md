# 变更状态

mode: standard
档位: L
形态: PC 管理端 + 移动端（Go + Gin + GORM / Vue3 + Element Plus / uniapp H5）
技术栈: Go 1.26 + Gin + GORM + SQLite/MySQL；Vue3 + Element Plus + Pinia；Node 22
验收方式: make test / make lint / make smoke-i2 / make uat-i2 / 前端 build / 移动端走查 / 浏览器走查
验收门槛: UAT-02 全链路通过；D-16 池工可用性 3–5 人测试；DA-01/DA-06 数据到位后替换演示配方
更新: 2026-12-09
进度: 46/49（保留 4.3 超 5% 领料审批与改选原因、5.1 配方版本对比/在线编辑、5.3 PC 改选批次原因）
验收: 核心链路通过（含待人工确认 D-16 / DA-01 / DA-06）；证据 `docs/验收记录-I-2.md`
