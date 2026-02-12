<template>
  <el-card shadow="never">
    <el-table :data="logs" stripe v-loading="loading" empty-text="暂无日志记录">
      <el-table-column prop="id" label="ID" width="80" align="center" />
      <el-table-column prop="action" label="操作类型" width="130" align="center">
        <template #default="{ row }">
          <el-tag
            :type="getTagType(row.action)"
            size="small"
            effect="light"
          >
            {{ row.action }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="detail" label="详情" min-width="300">
        <template #default="{ row }">
          <span style="color: #606266;">{{ row.detail }}</span>
        </template>
      </el-table-column>
      <el-table-column prop="created_at" label="操作时间" width="200">
        <template #default="{ row }">
          {{ formatDate(row.created_at) }}
        </template>
      </el-table-column>
    </el-table>

    <div style="margin-top: 20px; display: flex; justify-content: flex-end;">
      <el-pagination
        v-model:current-page="page"
        v-model:page-size="pageSize"
        :page-sizes="[20, 50, 100]"
        :total="total"
        layout="total, sizes, prev, pager, next"
        @size-change="fetchLogs"
        @current-change="fetchLogs"
      />
    </div>
  </el-card>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { getLogs } from '../api'
import { ElMessage } from 'element-plus'

const loading = ref(false)
const logs = ref([])
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)

const formatDate = (dateStr) => {
  if (!dateStr) return ''
  return new Date(dateStr).toLocaleString('zh-CN')
}

const getTagType = (action) => {
  const typeMap = {
    '添加会员': 'success',
    '修改会员': 'warning',
    '删除会员': 'danger',
    '充值': 'success',
    '扣费': 'danger',
    '修改设置': 'info',
    '手动备份': 'info',
    '数据备份': 'info',
  }
  return typeMap[action] || ''
}

const fetchLogs = async () => {
  loading.value = true
  try {
    const { data } = await getLogs({
      page: page.value,
      page_size: pageSize.value,
    })
    logs.value = data.data || []
    total.value = data.total
  } catch {
    ElMessage.error('获取日志失败')
  } finally {
    loading.value = false
  }
}

onMounted(fetchLogs)
</script>
