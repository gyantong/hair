<template>
  <div v-loading="loading">
    <!-- 今日数据 -->
    <div style="margin-bottom: 12px; font-size: 14px; color: #909399;">今日数据</div>
    <el-row :gutter="16" style="margin-bottom: 24px;">
      <el-col :span="8">
        <el-card shadow="never" class="stat-card">
          <div class="stat-card-body">
            <div class="stat-icon" style="background: linear-gradient(135deg, #667eea, #764ba2);">
              <el-icon :size="28"><UserFilled /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ stats.today_new_members }}</div>
              <div class="stat-label">今日新增会员</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="8">
        <el-card shadow="never" class="stat-card">
          <div class="stat-card-body">
            <div class="stat-icon" style="background: linear-gradient(135deg, #43e97b, #38f9d7);">
              <el-icon :size="28"><Top /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">¥{{ stats.today_recharge?.toFixed(2) }}</div>
              <div class="stat-label">今日充值金额</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="8">
        <el-card shadow="never" class="stat-card">
          <div class="stat-card-body">
            <div class="stat-icon" style="background: linear-gradient(135deg, #f093fb, #f5576c);">
              <el-icon :size="28"><Bottom /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">¥{{ stats.today_deduction?.toFixed(2) }}</div>
              <div class="stat-label">今日扣费金额</div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 总计数据 -->
    <div style="margin-bottom: 12px; font-size: 14px; color: #909399;">总计数据</div>
    <el-row :gutter="16">
      <el-col :span="6">
        <el-card shadow="never" class="stat-card">
          <div class="stat-card-body">
            <div class="stat-icon" style="background: linear-gradient(135deg, #409EFF, #36D1DC);">
              <el-icon :size="28"><User /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ stats.member_count }}</div>
              <div class="stat-label">会员总数</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="never" class="stat-card">
          <div class="stat-card-body">
            <div class="stat-icon" style="background: linear-gradient(135deg, #67C23A, #56ab2f);">
              <el-icon :size="28"><TrendCharts /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">¥{{ stats.total_recharge?.toFixed(2) }}</div>
              <div class="stat-label">总充值金额</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="never" class="stat-card">
          <div class="stat-card-body">
            <div class="stat-icon" style="background: linear-gradient(135deg, #F56C6C, #eb3349);">
              <el-icon :size="28"><Minus /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">¥{{ stats.total_deduction?.toFixed(2) }}</div>
              <div class="stat-label">总扣费金额</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="never" class="stat-card">
          <div class="stat-card-body">
            <div class="stat-icon" style="background: linear-gradient(135deg, #E6A23C, #f7971e);">
              <el-icon :size="28"><Wallet /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">¥{{ stats.total_balance?.toFixed(2) }}</div>
              <div class="stat-label">会员总余额</div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { getStats } from '../api'
import { ElMessage } from 'element-plus'

const loading = ref(false)
const stats = ref({
  member_count: 0,
  total_recharge: 0,
  total_deduction: 0,
  total_balance: 0,
  today_new_members: 0,
  today_recharge: 0,
  today_deduction: 0,
})

const fetchStats = async () => {
  loading.value = true
  try {
    const { data } = await getStats()
    stats.value = data
  } catch {
    ElMessage.error('获取统计数据失败')
  } finally {
    loading.value = false
  }
}

onMounted(fetchStats)
</script>

<style scoped>
.stat-card {
  border-radius: 12px;
  transition: transform 0.2s;
}

.stat-card:hover {
  transform: translateY(-2px);
}

.stat-card :deep(.el-card__body) {
  padding: 20px;
}

.stat-card-body {
  display: flex;
  align-items: center;
  gap: 16px;
}

.stat-icon {
  width: 56px;
  height: 56px;
  border-radius: 14px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #fff;
  flex-shrink: 0;
}

.stat-info {
  flex: 1;
  min-width: 0;
}

.stat-value {
  font-size: 22px;
  font-weight: 700;
  color: #303133;
  line-height: 1.2;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.stat-label {
  font-size: 13px;
  color: #909399;
  margin-top: 4px;
}
</style>
