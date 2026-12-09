// 收购单离线队列：断网也能开单，联网后按 client_uuid 幂等补传。
//
// 设计要点：
//   1. 入队即生成 client_uuid 并持久化到 localStorage，重复补传由后端唯一索引去重；
//   2. 同步逐条发送 /purchase-receipts/sync，成功的移出队列，失败的保留并记原因；
//   3. 不做定时器轮询：调用方在页面激活 / 网络恢复时主动 flush，避免后台偷偷发请求。
const KEY = 'qm_purchase_offline_queue'

function read() {
  try {
    const raw = localStorage.getItem(KEY)
    const list = raw ? JSON.parse(raw) : []
    return Array.isArray(list) ? list : []
  } catch (e) {
    return []
  }
}

function write(list) {
  localStorage.setItem(KEY, JSON.stringify(list))
}

export function newClientUUID() {
  if (window.crypto?.randomUUID) return window.crypto.randomUUID()
  return `m-${Date.now()}-${Math.random().toString(16).slice(2, 10)}`
}

export function enqueue(payload) {
  const list = read()
  const item = {
    ...payload,
    client_uuid: payload.client_uuid || newClientUUID(),
    queued_at: new Date().toISOString(),
    last_error: '',
  }
  list.unshift(item)
  write(list)
  return item
}

export function pendingList() {
  return read()
}

export function pendingCount() {
  return read().length
}

export function remove(clientUUID) {
  write(read().filter((it) => it.client_uuid !== clientUUID))
}

export function markError(clientUUID, message) {
  const list = read()
  const hit = list.find((it) => it.client_uuid === clientUUID)
  if (hit) {
    hit.last_error = message || '同步失败'
    write(list)
  }
}

// flush 返回 { success, failed }。调用方据此提示，不在这里弹 toast。
export async function flush(syncFn) {
  const list = read()
  if (!list.length) return { success: 0, failed: 0 }
  let success = 0
  let failed = 0
  for (const item of list) {
    try {
      const res = await syncFn([item])
      const row = res?.data?.results?.[0]
      if (row && row.error) {
        markError(item.client_uuid, row.error)
        failed += 1
      } else {
        remove(item.client_uuid)
        success += 1
      }
    } catch (e) {
      markError(item.client_uuid, e?.message || '网络异常')
      failed += 1
    }
  }
  return { success, failed }
}
