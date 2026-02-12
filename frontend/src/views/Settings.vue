<template>
  <div>
    <!-- 系统设置 -->
    <el-card shadow="never" style="max-width: 640px; margin-bottom: 20px;">
      <template #header>
        <div style="display: flex; align-items: center; gap: 8px;">
          <el-icon :size="18"><Setting /></el-icon>
          <span style="font-size: 16px; font-weight: 600;">基本设置</span>
        </div>
      </template>
      <el-form :model="form" label-width="120px" v-loading="loading" style="max-width: 480px;">
        <el-form-item label="店长手机号">
          <el-input v-model="form.phone" placeholder="请输入店长手机号" maxlength="11" />
        </el-form-item>
        <el-form-item label="店长邮箱">
          <el-input v-model="form.email" placeholder="请输入邮箱（用于接收备份）" />
        </el-form-item>
        <el-form-item label="默认扣费金额">
          <el-input-number v-model="form.default_deduction" :min="0" :precision="2" style="width: 180px;" />
          <span style="margin-left: 8px; color: #909399;">元/次</span>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSave" :loading="saving">
            <el-icon><Check /></el-icon> 保存设置
          </el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- 数据备份 -->
    <el-card shadow="never" style="max-width: 640px;">
      <template #header>
        <div style="display: flex; align-items: center; gap: 8px;">
          <el-icon :size="18"><FolderOpened /></el-icon>
          <span style="font-size: 16px; font-weight: 600;">数据备份</span>
        </div>
      </template>
      <el-alert
        title="系统每天 23:00 自动备份会员数据并发送至店长邮箱"
        type="info"
        :closable="false"
        show-icon
        style="margin-bottom: 20px;"
      />
      <div style="display: flex; gap: 12px; flex-wrap: wrap;">
        <el-button type="success" @click="handleDownload" :loading="downloading">
          <el-icon><Download /></el-icon> 下载 Excel
        </el-button>
        <el-button type="primary" @click="handleBackup" :loading="backupLoading">
          <el-icon><DocumentCopy /></el-icon> 手动备份
        </el-button>
        <el-button type="warning" @click="handleSendEmail" :loading="emailLoading">
          <el-icon><Message /></el-icon> 备份并发送邮件
        </el-button>
      </div>
      <div style="margin-top: 16px; padding: 12px; background: #f5f7fa; border-radius: 8px;">
        <div style="font-size: 13px; color: #606266; line-height: 1.8;">
          <p><strong>说明：</strong>系统每天 23:00 自动备份会员数据并发送至上方配置的店长邮箱。</p>
          <p>发件邮箱：<span style="color: #409EFF;">862422385@qq.com</span></p>
        </div>
      </div>
    </el-card>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { getSettings, updateSettings, manualBackup, sendBackupEmail, downloadBackup } from '../api'
import { ElMessage } from 'element-plus'

const loading = ref(false)
const saving = ref(false)
const backupLoading = ref(false)
const emailLoading = ref(false)
const downloading = ref(false)

const form = ref({
  phone: '',
  email: '',
  default_deduction: 30,
})

const fetchSettings = async () => {
  loading.value = true
  try {
    const { data } = await getSettings()
    form.value = {
      phone: data.phone || '',
      email: data.email || '',
      default_deduction: data.default_deduction || 30,
    }
  } catch {
    ElMessage.error('获取设置失败')
  } finally {
    loading.value = false
  }
}

const handleSave = async () => {
  saving.value = true
  try {
    await updateSettings(form.value)
    ElMessage.success('保存成功')
  } catch {
    ElMessage.error('保存失败')
  } finally {
    saving.value = false
  }
}

const handleBackup = async () => {
  backupLoading.value = true
  try {
    const { data } = await manualBackup()
    ElMessage.success(data.message || '备份成功')
  } catch (err) {
    ElMessage.error(err.response?.data?.error || '备份失败')
  } finally {
    backupLoading.value = false
  }
}

const handleSendEmail = async () => {
  if (!form.value.email) {
    ElMessage.warning('请先设置店长邮箱')
    return
  }
  emailLoading.value = true
  try {
    await sendBackupEmail()
    ElMessage.success('邮件发送成功')
  } catch (err) {
    ElMessage.error(err.response?.data?.error || '发送失败')
  } finally {
    emailLoading.value = false
  }
}

const handleDownload = async () => {
  downloading.value = true
  try {
    const response = await downloadBackup()
    const url = window.URL.createObjectURL(new Blob([response.data]))
    const link = document.createElement('a')
    link.href = url
    link.download = `会员数据_${new Date().toISOString().split('T')[0]}.xlsx`
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    window.URL.revokeObjectURL(url)
    ElMessage.success('下载成功')
  } catch {
    ElMessage.error('下载失败')
  } finally {
    downloading.value = false
  }
}

onMounted(fetchSettings)
</script>
