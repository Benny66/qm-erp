<template>
  <div>
    <el-card shadow="never">
      <div class="toolbar">
        <el-input v-model="keyword" placeholder="编码/名称" clearable style="width: 200px" @keyup.enter="load" />
        <el-select v-model="category" placeholder="类别" clearable style="width: 140px"><el-option v-for="c in categories" :key="c" :label="c" :value="c" /></el-select>
        <el-button type="primary" @click="load">查询</el-button>
        <div class="spacer" />
        <el-button v-permission="'qc_items:edit'" type="primary" @click="openCreate">新增项目</el-button>
      </div>
      <el-table :data="list" v-loading="loading" border>
        <el-table-column prop="code" label="编码" width="130" />
        <el-table-column prop="name" label="项目" min-width="160" />
        <el-table-column prop="category" label="类别" width="110" />
        <el-table-column prop="unit" label="单位" width="80" />
        <el-table-column prop="standard_value" label="标准值" min-width="150" />
        <el-table-column prop="method" label="方法" min-width="130" />
        <el-table-column prop="status" label="启用" width="80"><template #default="{ row }">{{ row.status ? '是' : '否' }}</template></el-table-column>
      </el-table>
    </el-card>
    <el-dialog v-model="visible" title="新增检验项目" width="540px">
      <el-form label-width="90px">
        <el-form-item label="编码"><el-input v-model="form.code" /></el-form-item>
        <el-form-item label="名称"><el-input v-model="form.name" /></el-form-item>
        <el-form-item label="类别"><el-select v-model="form.category" style="width: 100%"><el-option v-for="c in categories" :key="c" :label="c" :value="c" /></el-select></el-form-item>
        <el-form-item label="单位"><el-input v-model="form.unit" /></el-form-item>
        <el-form-item label="标准值"><el-input v-model="form.standard_value" /></el-form-item>
        <el-form-item label="方法"><el-input v-model="form.method" /></el-form-item>
        <el-form-item label="依据"><el-input v-model="form.basis" /></el-form-item>
      </el-form>
      <template #footer><el-button @click="visible = false">取消</el-button><el-button type="primary" @click="save">保存</el-button></template>
    </el-dialog>
  </div>
</template>
<script setup>
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { getQcItemList, createQcItem } from '@/api'
const categories = ['感官','理化','微生物','农残']
const list = ref([]); const loading = ref(false); const keyword = ref(''); const category = ref(''); const visible = ref(false)
const form = reactive({ code: '', name: '', category: '理化', unit: '', standard_value: '', method: '', basis: '', status: 1 })
async function load() { loading.value = true; try { list.value = await getQcItemList({ keyword: keyword.value, category: category.value }) } finally { loading.value = false } }
function openCreate() { visible.value = true }
async function save() { if (!form.code || !form.name) return ElMessage.warning('请填写编码与名称'); await createQcItem(form); ElMessage.success('已保存'); visible.value = false; load() }
onMounted(load)
</script>
<style scoped>.toolbar { display: flex; gap: 8px; margin-bottom: 12px; } .spacer { flex: 1; }</style>
