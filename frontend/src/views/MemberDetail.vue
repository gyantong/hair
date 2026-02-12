<template>
  <div v-loading="loading">
    <!-- 顶部操作栏 -->
    <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px;">
      <el-button size="large" @click="$router.push('/members')" style="font-size: 15px; padding: 12px 24px;">
        <el-icon :size="18"><ArrowLeft /></el-icon> 返回会员列表
      </el-button>
      <div style="display: flex; gap: 10px;">
        <el-button type="warning" @click="showEditDialog">
          <el-icon><Edit /></el-icon> 编辑信息
        </el-button>
        <el-button type="danger" plain @click="handleDelete">
          <el-icon><Delete /></el-icon> 删除会员
        </el-button>
      </div>
    </div>

    <!-- 会员信息卡片 -->
    <el-card shadow="never" style="margin-bottom: 20px;">
      <template #header>
        <span style="font-size: 16px; font-weight: 600;">会员信息</span>
      </template>
      <el-descriptions :column="3" border>
        <el-descriptions-item label="姓名">
          <span style="font-weight: 500; font-size: 15px;">{{ member.name }}</span>
        </el-descriptions-item>
        <el-descriptions-item label="性别">
          <el-tag :type="member.gender === '男' ? '' : 'danger'" size="small" effect="light">
            {{ member.gender }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="年龄">{{ member.age }} 岁</el-descriptions-item>
        <el-descriptions-item label="联系方式">{{ member.phone }}</el-descriptions-item>
        <el-descriptions-item label="当前余额">
          <span style="color: #e6a23c; font-size: 20px; font-weight: 700;">
            ¥{{ member.balance?.toFixed(2) }}
          </span>
        </el-descriptions-item>
        <el-descriptions-item label="注册时间">{{ formatDate(member.created_at) }}</el-descriptions-item>
      </el-descriptions>
    </el-card>

    <!-- 扣费操作区 -->
    <el-card shadow="never" style="margin-bottom: 20px;">
      <template #header>
        <span style="font-size: 16px; font-weight: 600;">扣费</span>
      </template>
      <el-form label-width="80px">
        <el-form-item label="扣费项目">
          <div style="display: flex; gap: 8px;">
            <el-button
              v-for="item in deductTypes"
              :key="item"
              :type="deductForm.remark === item ? 'danger' : ''"
              :plain="deductForm.remark !== item"
              @click="deductForm.remark = item"
              size="large"
            >
              {{ item }}
            </el-button>
          </div>
        </el-form-item>
        <el-form-item label="自定义备注">
          <el-input v-model="deductForm.customRemark" placeholder="如需自定义请输入（会覆盖上方选择）" style="width: 280px;" />
        </el-form-item>
        <el-form-item label="扣费金额">
          <el-input-number v-model="deductForm.amount" :min="0.01" :precision="2" style="width: 180px;" />
          <span style="margin-left: 6px; color: #909399;">元</span>
        </el-form-item>
        <el-form-item label="操作密码">
          <el-input v-model="deductForm.password" type="password" placeholder="请输入操作密码" style="width: 200px;" show-password />
        </el-form-item>
        <el-form-item>
          <el-button type="danger" size="large" @click="handleDeduct" :loading="deducting">
            <el-icon><Remove /></el-icon> 确认扣费
          </el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- 交易记录 -->
    <el-card shadow="never">
      <template #header>
        <span style="font-size: 16px; font-weight: 600;">交易记录</span>
      </template>
      <el-table :data="transactions" stripe v-loading="txLoading" empty-text="暂无交易记录">
        <el-table-column prop="id" label="流水号" width="80" align="center" />
        <el-table-column prop="type" label="类型" width="100" align="center">
          <template #default="{ row }">
            <el-tag :type="row.type === 'recharge' ? 'success' : 'danger'" size="small">
              {{ row.type === 'recharge' ? '充值' : '扣费' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="amount" label="金额(元)" width="140" align="right">
          <template #default="{ row }">
            <span
              :style="{ color: row.type === 'recharge' ? '#67c23a' : '#f56c6c', fontWeight: '600', fontSize: '15px' }"
            >
              {{ row.type === 'recharge' ? '+' : '-' }}¥{{ row.amount.toFixed(2) }}
            </span>
          </template>
        </el-table-column>
        <el-table-column prop="remark" label="备注" min-width="150">
          <template #default="{ row }">
            <span style="color: #606266;">{{ row.remark || '-' }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="交易时间" width="200">
          <template #default="{ row }">
            {{ formatDate(row.created_at) }}
          </template>
        </el-table-column>
      </el-table>

      <div style="margin-top: 20px; display: flex; justify-content: flex-end;">
        <el-pagination
          v-model:current-page="txPage"
          v-model:page-size="txPageSize"
          :total="txTotal"
          layout="total, prev, pager, next"
          @current-change="fetchTransactions"
        />
      </div>
    </el-card>

    <!-- 编辑会员弹窗 -->
    <el-dialog
      v-model="editDialogVisible"
      title="编辑会员信息"
      width="480px"
      :close-on-click-modal="false"
    >
      <el-form :model="editForm" label-width="90px" :rules="editRules" ref="editFormRef">
        <el-form-item label="姓名" prop="name">
          <el-input v-model="editForm.name" placeholder="请输入姓名" maxlength="20" />
        </el-form-item>
        <el-form-item label="性别" prop="gender">
          <el-radio-group v-model="editForm.gender">
            <el-radio value="男">男</el-radio>
            <el-radio value="女">女</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="年龄" prop="age">
          <el-input-number v-model="editForm.age" :min="1" :max="120" style="width: 160px;" />
        </el-form-item>
        <el-form-item label="联系方式" prop="phone">
          <el-input v-model="editForm.phone" placeholder="请输入手机号" maxlength="11" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="editDialogVisible = false">取 消</el-button>
        <el-button type="primary" @click="handleEditSubmit" :loading="editSubmitting">保存修改</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getMember, getTransactions, deduct, getSettings, updateMember, deleteMember } from '../api'
import { ElMessage, ElMessageBox } from 'element-plus'

const route = useRoute()
const router = useRouter()
const memberId = route.params.id

const loading = ref(false)
const txLoading = ref(false)
const deducting = ref(false)
const member = ref({})
const transactions = ref([])
const txPage = ref(1)
const txPageSize = ref(20)
const txTotal = ref(0)

// 扣费
const deductTypes = ['理发', '染发', '烫发']
const deductForm = ref({
  amount: 30,
  remark: '理发',
  customRemark: '',
  password: '',
})

// 编辑
const editDialogVisible = ref(false)
const editSubmitting = ref(false)
const editFormRef = ref(null)
const editForm = ref({ name: '', gender: '男', age: 25, phone: '' })
const editRules = {
  name: [{ required: true, message: '请输入姓名', trigger: 'blur' }],
  gender: [{ required: true, message: '请选择性别', trigger: 'change' }],
  phone: [
    { required: true, message: '请输入联系方式', trigger: 'blur' },
    { pattern: /^1[3-9]\d{9}$/, message: '请输入正确的手机号', trigger: 'blur' },
  ],
}

const formatDate = (dateStr) => {
  if (!dateStr) return ''
  return new Date(dateStr).toLocaleString('zh-CN')
}

const fetchMember = async () => {
  loading.value = true
  try {
    const { data } = await getMember(memberId)
    member.value = data
  } catch {
    ElMessage.error('获取会员信息失败')
  } finally {
    loading.value = false
  }
}

const fetchTransactions = async () => {
  txLoading.value = true
  try {
    const { data } = await getTransactions(memberId, {
      page: txPage.value,
      page_size: txPageSize.value,
    })
    transactions.value = data.data || []
    txTotal.value = data.total
  } catch {
    ElMessage.error('获取交易记录失败')
  } finally {
    txLoading.value = false
  }
}

const loadDefaultDeduction = async () => {
  try {
    const { data } = await getSettings()
    if (data.default_deduction > 0) {
      deductForm.value.amount = data.default_deduction
    }
  } catch { /* use default */ }
}

// 扣费
const handleDeduct = async () => {
  if (!deductForm.value.password) {
    ElMessage.warning('请输入操作密码')
    return
  }
  if (deductForm.value.amount <= 0) {
    ElMessage.warning('扣费金额必须大于0')
    return
  }

  const remark = deductForm.value.customRemark.trim() || deductForm.value.remark
  deducting.value = true
  try {
    const { data } = await deduct(memberId, {
      amount: deductForm.value.amount,
      remark: remark,
      password: deductForm.value.password,
    })
    ElMessage.success(`扣费成功，当前余额: ¥${data.balance.toFixed(2)}`)
    deductForm.value.customRemark = ''
    deductForm.value.password = ''
    fetchMember()
    fetchTransactions()
  } catch (err) {
    ElMessage.error(err.response?.data?.error || '扣费失败')
  } finally {
    deducting.value = false
  }
}

// 编辑
const showEditDialog = () => {
  editForm.value = {
    name: member.value.name,
    gender: member.value.gender,
    age: member.value.age,
    phone: member.value.phone,
  }
  editDialogVisible.value = true
}

const handleEditSubmit = async () => {
  try {
    await editFormRef.value.validate()
  } catch { return }

  editSubmitting.value = true
  try {
    await updateMember(memberId, editForm.value)
    ElMessage.success('修改成功')
    editDialogVisible.value = false
    fetchMember()
  } catch (err) {
    ElMessage.error(err.response?.data?.error || '修改失败')
  } finally {
    editSubmitting.value = false
  }
}

// 删除
const handleDelete = async () => {
  let password
  try {
    const { value } = await ElMessageBox.prompt(
      `确定要删除会员「${member.value.name}」吗？该操作不可恢复！请输入操作密码确认。`,
      '删除会员',
      {
        inputType: 'password',
        inputPlaceholder: '请输入操作密码',
        confirmButtonText: '确认删除',
        cancelButtonText: '取消',
        confirmButtonClass: 'el-button--danger',
        inputValidator: (val) => {
          if (!val || !val.trim()) return '请输入密码'
          return true
        },
      }
    )
    password = value
  } catch { return }

  try {
    await deleteMember(memberId, { password })
    ElMessage.success('删除成功')
    router.push('/members')
  } catch (err) {
    ElMessage.error(err.response?.data?.error || '删除失败')
  }
}

onMounted(() => {
  fetchMember()
  fetchTransactions()
  loadDefaultDeduction()
})
</script>

<style scoped>
.operation-section {
  padding: 16px;
  border-radius: 8px;
  background: #fafafa;
}
</style>
