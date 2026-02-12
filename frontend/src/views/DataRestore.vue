<template>
  <div class="data-restore">
    <!-- Excel 恢复操作区 -->
    <el-card class="restore-card" shadow="never">
      <template #header>
        <div class="card-header">
          <el-icon :size="22" color="#409EFF"><Upload /></el-icon>
          <span>Excel 文件恢复</span>
        </div>
      </template>
      <el-form label-width="100px" class="restore-form">
        <el-form-item label="选择文件">
          <el-upload
            ref="uploadRef"
            :auto-upload="false"
            :limit="1"
            accept=".xlsx,.xls"
            :on-change="handleFileChange"
            :on-remove="handleFileRemove"
          >
            <template #trigger>
              <el-button type="primary" plain>
                <el-icon><Upload /></el-icon> 选择 Excel 文件
              </el-button>
            </template>
            <template #tip>
              <div class="el-upload__tip">仅支持 .xlsx 格式的备份文件</div>
            </template>
          </el-upload>
        </el-form-item>
        <el-form-item label="操作密码">
          <el-input
            v-model="password"
            type="password"
            placeholder="请输入充值密码"
            show-password
            style="width: 300px;"
          />
        </el-form-item>
        <el-form-item>
          <el-button
            type="primary"
            size="large"
            :loading="restoring"
            :disabled="!selectedFile || !password"
            @click="handleRestore"
          >
            <el-icon><RefreshRight /></el-icon>
            {{ restoring ? '恢复中...' : '开始恢复' }}
          </el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- 恢复结果 -->
    <el-card v-if="restoreResult" class="result-card" shadow="never">
      <template #header>
        <div class="card-header">
          <el-icon :size="22" color="#67C23A"><SuccessFilled /></el-icon>
          <span>恢复结果</span>
        </div>
      </template>
      <el-descriptions :column="1" border>
        <el-descriptions-item label="新增会员">
          <el-tag type="success">{{ restoreResult.member_count }} 人</el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="跳过已存在">
          <el-tag type="info">{{ restoreResult.skip_count }} 人</el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="恢复交易记录">
          <el-tag type="primary">{{ restoreResult.tx_count }} 条</el-tag>
        </el-descriptions-item>
      </el-descriptions>
    </el-card>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { restoreFromExcel } from '../api'

const uploadRef = ref(null)
const selectedFile = ref(null)
const password = ref('')
const restoring = ref(false)
const restoreResult = ref(null)

const handleFileChange = (file) => {
  selectedFile.value = file.raw
}

const handleFileRemove = () => {
  selectedFile.value = null
}

const handleRestore = async () => {
  if (!selectedFile.value) {
    ElMessage.warning('请先选择 Excel 备份文件')
    return
  }
  if (!password.value) {
    ElMessage.warning('请输入操作密码')
    return
  }

  try {
    await ElMessageBox.confirm(
      '确定要从 Excel 文件恢复数据吗？已存在的会员不会被重复导入。',
      '确认恢复',
      { confirmButtonText: '确定恢复', cancelButtonText: '取消', type: 'warning' }
    )
  } catch {
    return
  }

  restoring.value = true
  restoreResult.value = null

  try {
    const formData = new FormData()
    formData.append('file', selectedFile.value)
    formData.append('password', password.value)

    const res = await restoreFromExcel(formData)
    restoreResult.value = res.data
    ElMessage.success(res.data.message)

    // 清空表单
    password.value = ''
    selectedFile.value = null
    if (uploadRef.value) {
      uploadRef.value.clearFiles()
    }
  } catch (err) {
    const msg = err.response?.data?.error || '恢复失败，请检查文件格式'
    ElMessage.error(msg)
  } finally {
    restoring.value = false
  }
}
</script>

<style scoped>
.data-restore {
  max-width: 900px;
}

.card-header {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 16px;
  font-weight: 600;
}

.restore-card {
  margin-bottom: 20px;
}

.restore-form {
  max-width: 600px;
}

.result-card {
  margin-bottom: 20px;
}
</style>
