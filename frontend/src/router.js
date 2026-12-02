import { createRouter, createWebHistory } from 'vue-router'
const DepartmentDashboardView = () => import('./views/DepartmentDashboardView.vue')
const CommitsDashboardView = () => import('./views/CommitsDashboardView.vue')
const ProjectContributionsView = () => import('./views/ProjectDashboardView.vue')
const SyncView = () => import('./views/SyncView.vue')
const SettingsView = () => import('./views/SettingsView.vue')
const LoginView = () => import('./views/LoginView.vue')
const PermissionsTreeView = () => import('./views/PermissionsTreeView.vue')
const PermissionsUserView = () => import('./views/PermissionsUserView.vue')

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/login', component: LoginView, meta: { public: true } },
    { path: '/', component: DepartmentDashboardView, meta: { title: '部门总览' } },
    { path: '/project-overview', component: ProjectContributionsView, meta: { title: '项目总览' } },
    { path: '/contributions-overview', component: CommitsDashboardView, meta: { title: '个人总览' } },
    { path: '/sync', component: SyncView, meta: { title: '同步中心' } },
    { path: '/settings', component: SettingsView, meta: { title: '数据源配置' } },
    { path: '/permissions/tree', component: PermissionsTreeView, meta: { title: '群组权限' } },
    { path: '/permissions/user', component: PermissionsUserView, meta: { title: '人员权限' } }
  ]
})
router.beforeEach((to) => {
  if (!to.meta.public && !localStorage.getItem('analytics_token')) return '/login'
  if (to.path === '/login' && localStorage.getItem('analytics_token')) return '/'
})
export default router
