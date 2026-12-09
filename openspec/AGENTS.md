# 本项目的规格交付约定

本文件由 `wbspec init` 生成，再次执行不会覆盖；可以按项目需要修改。

- 进度真源：`openspec/changes/<name>/tasks.md` 的勾选状态，不依据对话记忆
- 在途变更：运行 `wbspec resume`；命令不可用时用 `sh <包目录>/bin/wbspec` 或 `node <包目录>/bin/wbspec.cjs`
- 每个变更的 `state.md` 记录模式（standard / fast / degraded）、档位与三条已定假设
- 恢复时先报「已完成 N / 剩余 M」，从第一个未勾选任务继续，不重做已完成任务
- 不要手工移动归档目录，也不要手工拼接主规格
