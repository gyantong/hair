<template>
  <div>
    <!-- 搜索会员 -->
    <el-card shadow="never" style="margin-bottom: 20px;">
      <template #header>
        <div style="display: flex; align-items: center; gap: 8px;">
          <el-icon :size="18"><Search /></el-icon>
          <span style="font-size: 16px; font-weight: 600;">搜索会员</span>
        </div>
      </template>
      <div style="display: flex; gap: 12px; align-items: center;">
        <el-input
          v-model="searchText"
          placeholder="输入会员姓名或手机号搜索"
          clearable
          @clear="clearSearch"
          @keyup.enter="handleSearch"
          style="width: 320px;"
        >
          <template #prefix>
            <el-icon><Search /></el-icon>
          </template>
        </el-input>
        <el-button type="primary" @click="handleSearch" :loading="searching">
          <el-icon><Search /></el-icon> 搜索
        </el-button>
      </div>

      <!-- 搜索结果列表 -->
      <div v-if="searchResults.length > 0" style="margin-top: 16px;">
        <el-table
          :data="searchResults"
          stripe
          highlight-current-row
          @current-change="handleSelectMember"
          style="width: 100%;"
        >
          <el-table-column prop="id" label="ID" width="70" align="center" />
          <el-table-column prop="name" label="姓名" width="120">
            <template #default="{ row }">
              <span style="font-weight: 500;">{{ row.name }}</span>
            </template>
          </el-table-column>
          <el-table-column prop="gender" label="性别" width="80" align="center">
            <template #default="{ row }">
              <el-tag :type="row.gender === '男' ? '' : 'danger'" size="small" effect="light">
                {{ row.gender }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="phone" label="联系方式" width="140" />
          <el-table-column prop="balance" label="当前余额" width="130" align="right">
            <template #default="{ row }">
              <span style="color: #e6a23c; font-weight: 600;">¥{{ row.balance.toFixed(2) }}</span>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="120" align="center">
            <template #default="{ row }">
              <el-button
                type="success"
                size="small"
                plain
                @click="handleSelectMember(row)"
              >
                选择充值
              </el-button>
            </template>
          </el-table-column>
        </el-table>
      </div>

      <el-empty v-else-if="searched && searchResults.length === 0" description="未找到匹配的会员" />
    </el-card>

    <!-- 充值操作 -->
    <el-card v-if="selectedMember" shadow="never">
      <template #header>
        <div style="display: flex; align-items: center; gap: 8px;">
          <el-icon :size="18" color="#67c23a"><CirclePlus /></el-icon>
          <span style="font-size: 16px; font-weight: 600;">会员充值</span>
        </div>
      </template>

      <!-- 选中的会员信息 -->
      <div class="member-info-bar">
        <div class="info-item">
          <span class="info-label">会员姓名</span>
          <span class="info-value">{{ selectedMember.name }}</span>
        </div>
        <div class="info-item">
          <span class="info-label">联系方式</span>
          <span class="info-value">{{ selectedMember.phone }}</span>
        </div>
        <div class="info-item">
          <span class="info-label">当前余额</span>
          <span class="info-value" style="color: #e6a23c; font-size: 20px; font-weight: 700;">
            ¥{{ selectedMember.balance.toFixed(2) }}
          </span>
        </div>
        <el-button size="small" text type="info" @click="selectedMember = null">
          <el-icon><Close /></el-icon> 取消选择
        </el-button>
      </div>

      <el-divider />

      <!-- 充值表单 -->
      <el-form :inline="true" style="display: flex; align-items: flex-end; gap: 8px; flex-wrap: wrap;">
        <el-form-item label="充值金额">
          <el-input-number
            v-model="rechargeAmount"
            :min="0.01"
            :precision="2"
            :step="50"
            style="width: 180px;"
          />
          <span style="margin-left: 6px; color: #909399;">元</span>
        </el-form-item>
        <el-form-item label="备注">
          <el-input
            v-model="rechargeRemark"
            placeholder="可选备注信息"
            style="width: 200px;"
          />
        </el-form-item>
        <el-form-item>
          <el-button type="success" size="large" @click="handleRecharge" :loading="recharging">
            <el-icon><CirclePlus /></el-icon> 确认充值
          </el-button>
        </el-form-item>
      </el-form>

      <!-- 快捷金额 -->
      <div style="margin-top: 12px;">
        <span style="color: #909399; font-size: 13px; margin-right: 8px;">快捷金额：</span>
        <el-button
          v-for="amount in quickAmounts"
          :key="amount"
          size="small"
          :type="rechargeAmount === amount ? 'success' : ''"
          :plain="rechargeAmount !== amount"
          @click="rechargeAmount = amount"
        >
          ¥{{ amount }}
        </el-button>
      </div>
    </el-card>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { getMembers, recharge } from '../api'
import { ElMessage, ElMessageBox } from 'element-plus'

const searchText = ref('')
const searching = ref(false)
const searched = ref(false)
const searchResults = ref([])
const selectedMember = ref(null)
const rechargeAmount = ref(100)
const rechargeRemark = ref('')
const recharging = ref(false)
const quickAmounts = [50, 100, 200, 300, 500, 1000]

const handleSearch = async () => {
  if (!searchText.value.trim()) {
    ElMessage.warning('请输入会员姓名或手机号')
    return
  }
  searching.value = true
  searched.value = true
  try {
    const { data } = await getMembers({
      page: 1,
      page_size: 50,
      search: searchText.value.trim(),
    })
    searchResults.value = data.data || []
    if (searchResults.value.length === 0) {
      ElMessage.info('未找到匹配的会员')
    }
  } catch {
    ElMessage.error('搜索失败')
  } finally {
    searching.value = false
  }
}

const clearSearch = () => {
  searchResults.value = []
  searched.value = false
  selectedMember.value = null
}

const handleSelectMember = (row) => {
  if (row) {
    selectedMember.value = { ...row }
  }
}

const handleRecharge = async () => {
  if (!selectedMember.value) return
  if (rechargeAmount.value <= 0) {
    ElMessage.warning('充值金额必须大于0')
    return
  }

  // 弹出密码验证
  let password
  try {
    const { value } = await ElMessageBox.prompt(
      `请输入充值密码，确认为会员「${selectedMember.value.name}」充值 ¥${rechargeAmount.value.toFixed(2)}`,
      '密码验证',
      {
        inputType: 'password',
        inputPlaceholder: '请输入充值密码',
        confirmButtonText: '确认充值',
        cancelButtonText: '取消',
        inputValidator: (val) => {
          if (!val || !val.trim()) return '请输入密码'
          return true
        },
      }
    )
    password = value
  } catch {
    return // 用户取消
  }

  recharging.value = true
  try {
    const { data } = await recharge(selectedMember.value.id, {
      amount: rechargeAmount.value,
      remark: rechargeRemark.value,
      password: password,
    })
    ElMessage.success(`充值成功！当前余额: ¥${data.balance.toFixed(2)}`)
    // 更新显示的余额
    selectedMember.value.balance = data.balance
    // 同步更新搜索结果列表中的余额
    const idx = searchResults.value.findIndex(m => m.id === selectedMember.value.id)
    if (idx !== -1) {
      searchResults.value[idx].balance = data.balance
    }
    rechargeRemark.value = ''
  } catch (err) {
    ElMessage.error(err.response?.data?.error || '充值失败')
  } finally {
    recharging.value = false
  }
}
</script>

<style scoped>
.member-info-bar {
  display: flex;
  align-items: center;
  gap: 32px;
  padding: 16px 20px;
  background: #f0f9eb;
  border-radius: 8px;
  border: 1px solid #e1f3d8;
}

.info-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.info-label {
  font-size: 12px;
  color: #909399;
}

.info-value {
  font-size: 15px;
  font-weight: 500;
  color: #303133;
}
</style>
