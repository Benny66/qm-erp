// 统一处理后端返回的 xlsx blob：取 content-disposition 里的文件名，落盘。
export function saveResponseFile(res, fallbackName) {
  const blob = new Blob([res.data], {
    type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
  })
  let filename = fallbackName
  const cd = res.headers && res.headers['content-disposition']
  if (cd) {
    const m = /filename\*=UTF-8''([^;]+)/.exec(cd)
    if (m && m[1]) filename = decodeURIComponent(m[1])
  }
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
  URL.revokeObjectURL(url)
}

// 把 Element Plus 的 upload 组件文件包成 FormData（后端字段名固定 file）。
// extra 用于附加 owner_type / owner_id 等归属字段。
export function toUploadFormData(file, extra = {}) {
  const fd = new FormData()
  fd.append('file', file)
  Object.entries(extra).forEach(([key, value]) => {
    if (value !== undefined && value !== null) fd.append(key, value)
  })
  return fd
}
