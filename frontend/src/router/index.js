import { createRouter, createWebHistory } from 'vue-router'
import Layout from '../views/Layout.vue'

const routes = [
  {
    path: '/',
    component: Layout,
    redirect: '/members',
    children: [
      {
        path: 'members',
        name: 'MemberList',
        component: () => import('../views/MemberList.vue'),
        meta: { title: '会员管理' },
      },
      {
        path: 'members/:id',
        name: 'MemberDetail',
        component: () => import('../views/MemberDetail.vue'),
        meta: { title: '会员详情' },
      },
      {
        path: 'recharge',
        name: 'Recharge',
        component: () => import('../views/Recharge.vue'),
        meta: { title: '会员充值' },
      },
      {
        path: 'statistics',
        name: 'Statistics',
        component: () => import('../views/Statistics.vue'),
        meta: { title: '数据统计' },
      },
      {
        path: 'settings',
        name: 'Settings',
        component: () => import('../views/Settings.vue'),
        meta: { title: '系统设置' },
      },
      {
        path: 'logs',
        name: 'SystemLog',
        component: () => import('../views/SystemLog.vue'),
        meta: { title: '系统日志' },
      },
      {
        path: 'restore',
        name: 'DataRestore',
        component: () => import('../views/DataRestore.vue'),
        meta: { title: '数据恢复' },
      },
    ],
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

export default router
