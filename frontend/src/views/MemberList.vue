<template>
  <div>
    <!-- 搜索和操作栏 -->
    <el-card shadow="never" class="action-bar">
      <div style="display: flex; justify-content: space-between; align-items: center; flex-wrap: wrap; gap: 12px;">
        <div style="display: flex; gap: 12px; align-items: center;">
          <el-input
            v-model="searchText"
            placeholder="搜索姓名或手机号"
            clearable
            @clear="fetchMembers"
            @keyup.enter="fetchMembers"
            style="width: 260px;"
          >
            <template #prefix>
              <el-icon><Search /></el-icon>
            </template>
          </el-input>
          <el-button type="primary" @click="fetchMembers">
            <el-icon><Search /></el-icon> 搜索
          </el-button>
        </div>
        <el-button type="success" @click="showAddDialog">
          <el-icon><Plus /></el-icon> 添加会员
        </el-button>
      </div>
    </el-card>

    <!-- 会员列表表格 -->
    <el-card shadow="never" style="margin-top: 16px;">
      <el-table
        :data="members"
        stripe
        @sort-change="handleSortChange"
        style="width: 100%;"
        v-loading="loading"
        empty-text="暂无会员数据"
      >
        <el-table-column prop="id" label="ID" width="70" sortable="custom" align="center" />
        <el-table-column prop="name" label="姓名" width="120" sortable="custom">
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
        <el-table-column prop="age" label="年龄" width="80" sortable="custom" align="center" />
        <el-table-column prop="phone" label="联系方式" width="140" />
        <el-table-column prop="balance" label="余额(元)" width="130" sortable="custom" align="right">
          <template #default="{ row }">
            <span style="color: #e6a23c; font-weight: 600; font-size: 15px;">
              ¥{{ row.balance.toFixed(2) }}
            </span>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="注册时间" min-width="170" sortable="custom">
          <template #default="{ row }">
            {{ formatDate(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" fixed="right" width="180" align="center">
          <template #default="{ row }">
            <el-button type="primary" size="small" plain @click="goDetail(row.id)">
              <el-icon><View /></el-icon> 详情
            </el-button>
            <el-button type="danger" size="small" plain @click="openDeductDialog(row)">
              <el-icon><Scissor /></el-icon> 扣费
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
      <div style="margin-top: 20px; display: flex; justify-content: flex-end;">
        <el-pagination
          v-model:current-page="page"
          v-model:page-size="pageSize"
          :page-sizes="[10, 20, 50]"
          :total="total"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="fetchMembers"
          @current-change="fetchMembers"
        />
      </div>
    </el-card>

    <!-- 添加会员弹窗 -->
    <el-dialog
      v-model="dialogVisible"
      title="添加会员"
      width="480px"
      :close-on-click-modal="false"
    >
      <el-form :model="form" label-width="90px" :rules="rules" ref="formRef">
        <el-form-item label="姓名" prop="name">
          <el-input v-model="form.name" placeholder="请输入会员姓名" maxlength="20" />
        </el-form-item>
        <el-form-item label="性别" prop="gender">
          <el-radio-group v-model="form.gender">
            <el-radio value="男">男</el-radio>
            <el-radio value="女">女</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="年龄" prop="age">
          <el-input-number v-model="form.age" :min="1" :max="120" style="width: 160px;" />
        </el-form-item>
        <el-form-item label="联系方式" prop="phone">
          <el-input v-model="form.phone" placeholder="请输入手机号" maxlength="11" />
        </el-form-item>
        <el-form-item label="初始充值">
          <el-input-number v-model="form.balance" :min="0" :precision="2" style="width: 200px;" />
          <span style="margin-left: 8px; color: #909399;">元</span>
        </el-form-item>
        <el-form-item label="操作密码" prop="password">
          <el-input v-model="form.password" type="password" placeholder="请输入操作密码" style="width: 200px;" show-password />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取 消</el-button>
        <el-button type="primary" @click="handleSubmit" :loading="submitting">确 定</el-button>
      </template>
    </el-dialog>

    <!-- 扣费弹窗 -->
    <el-dialog
      v-model="deductDialogVisible"
      title="会员扣费"
      width="500px"
      :close-on-click-modal="false"
    >
      <div v-if="deductMember" style="margin-bottom: 16px; padding: 12px 16px; background: #fef0f0; border-radius: 8px; border: 1px solid #fde2e2;">
        <span style="color: #606266;">会员：</span>
        <span style="font-weight: 600; margin-right: 16px;">{{ deductMember.name }}</span>
        <span style="color: #606266;">余额：</span>
        <span style="color: #e6a23c; font-weight: 600;">¥{{ deductMember.balance.toFixed(2) }}</span>
      </div>
      <el-form label-width="80px">
        <el-form-item label="扣费项目">
          <div style="display: flex; gap: 8px;">
            <el-button
              v-for="item in deductTypes"
              :key="item"
              :type="deductForm.remark === item ? 'danger' : ''"
              :plain="deductForm.remark !== item"
              @click="deductForm.remark = item"
            >
              {{ item }}
            </el-button>
          </div>
        </el-form-item>
        <el-form-item label="自定义备注">
          <el-input v-model="deductForm.customRemark" placeholder="如需自定义请输入（会覆盖上方选择）" />
        </el-form-item>
        <el-form-item label="扣费金额">
          <el-input-number v-model="deductForm.amount" :min="0.01" :precision="2" style="width: 180px;" />
          <span style="margin-left: 6px; color: #909399;">元</span>
        </el-form-item>
        <el-form-item label="操作密码">
          <el-input v-model="deductForm.password" type="password" placeholder="请输入操作密码" style="width: 200px;" show-password />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="deductDialogVisible = false">取 消</el-button>
        <el-button type="danger" @click="handleDeduct" :loading="deducting">确认扣费</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { getMembers, createMember, deduct, getSettings } from '../api'
import { ElMessage } from 'element-plus'

const router = useRouter()
const members = ref([])
const loading = ref(false)
const submitting = ref(false)
const searchText = ref('')
const page = ref(1)
const pageSize = ref(10)
const total = ref(0)
const sortField = ref('created_at')
const sortOrder = ref('desc')
const dialogVisible = ref(false)
const formRef = ref(null)

const form = ref({
  name: '',
  gender: '男',
  age: 25,
  phone: '',
  balance: 0,
  password: '',
})

const rules = {
  name: [{ required: true, message: '请输入姓名', trigger: 'blur' }],
  gender: [{ required: true, message: '请选择性别', trigger: 'change' }],
  phone: [
    { required: true, message: '请输入联系方式', trigger: 'blur' },
    { pattern: /^1[3-9]\d{9}$/, message: '请输入正确的手机号', trigger: 'blur' },
  ],
  password: [{ required: true, message: '请输入操作密码', trigger: 'blur' }],
}

// 扣费相关
const deductDialogVisible = ref(false)
const deductMember = ref(null)
const deducting = ref(false)
const deductTypes = ['理发', '染发', '烫发']
const defaultDeduction = ref(30)
const deductForm = ref({
  amount: 30,
  remark: '理发',
  customRemark: '',
  password: '',
})

const loadDefaultDeduction = async () => {
  try {
    const { data } = await getSettings()
    if (data.default_deduction > 0) {
      defaultDeduction.value = data.default_deduction
    }
  } catch { /* use default */ }
}

const fetchMembers = async () => {
  loading.value = true
  try {
    const { data } = await getMembers({
      page: page.value,
      page_size: pageSize.value,
      search: searchText.value,
      sort_field: sortField.value,
      sort_order: sortOrder.value,
    })
    members.value = data.data || []
    total.value = data.total
  } catch {
    ElMessage.error('获取会员列表失败')
  } finally {
    loading.value = false
  }
}

const handleSortChange = ({ prop, order }) => {
  sortField.value = prop || 'created_at'
  sortOrder.value = order === 'ascending' ? 'asc' : 'desc'
  fetchMembers()
}

const formatDate = (dateStr) => {
  if (!dateStr) return ''
  return new Date(dateStr).toLocaleString('zh-CN')
}

const goDetail = (id) => {
  router.push(`/members/${id}`)
}

const showAddDialog = () => {
  form.value = { name: '', gender: '男', age: 25, phone: '', balance: 0, password: '' }
  dialogVisible.value = true
}

const handleSubmit = async () => {
  try {
    await formRef.value.validate()
  } catch { return }

  submitting.value = true
  try {
    await createMember(form.value)
    ElMessage.success('添加成功')
    dialogVisible.value = false
    fetchMembers()
  } catch (err) {
    ElMessage.error(err.response?.data?.error || '操作失败')
  } finally {
    submitting.value = false
  }
}

const openDeductDialog = (row) => {
  deductMember.value = { ...row }
  deductForm.value = {
    amount: defaultDeduction.value,
    remark: '理发',
    customRemark: '',
    password: '',
  }
  deductDialogVisible.value = true
}

const handleDeduct = async () => {
  if (!deductMember.value) return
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
    await deduct(deductMember.value.id, {
      amount: deductForm.value.amount,
      remark: remark,
      password: deductForm.value.password,
    })
    ElMessage.success('扣费成功')
    deductDialogVisible.value = false
    fetchMembers()
  } catch (err) {
    ElMessage.error(err.response?.data?.error || '扣费失败')
  } finally {
    deducting.value = false
  }
}

onMounted(() => {
  fetchMembers()
  loadDefaultDeduction()
})
</script>

<style scoped>
.action-bar {
  border-radius: 8px;
}
</style>
