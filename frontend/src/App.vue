<script setup>
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  Building2,
  ChartNoAxesCombined,
  UserRound,
  GitCommitHorizontal,
  FolderGit2,
  Network,
  UserCog,
  RefreshCw,
  SlidersHorizontal,
} from 'lucide-vue-next'

const route = useRoute()
const router = useRouter()
const isLogin = computed(() => route.path === '/login')
const links = [
  { to: '/', label: '部门总览', icon: Building2 },
  { to: '/project-overview', label: '项目总览', icon: FolderGit2 },
  { to: '/contributions-overview', label: '个人总览', icon: ChartNoAxesCombined },
  { to: '/permissions/tree', label: '群组权限', icon: Network },
  { to: '/permissions/user', label: '人员权限', icon: UserCog },
  { to: '/sync', label: '同步中心', icon: RefreshCw },
  { to: '/settings', label: '数据源配置', icon: SlidersHorizontal },
]
function logout() { localStorage.removeItem('analytics_token'); router.push('/login') }
</script>

<template>
  <RouterView v-if="isLogin" />
  <div v-else class="app-shell">
    <aside class="sidebar">
      <div class="brand"><span class="brand-mark"><GitCommitHorizontal :size="22" /></span><span>GitLab<br /><b>贡献分析</b></span></div>
      <nav aria-label="主导航">
        <RouterLink v-for="link in links" :key="link.to" :to="link.to" class="nav-link">
          <component :is="link.icon" :size="18" /><span>{{ link.label }}</span>
        </RouterLink>
      </nav>
      <div class="sidebar-bottom"><span class="status-dot"></span><span>本地数据仓库</span></div>
    </aside>
    <main class="main-content">
      <header class="topbar"><div><p class="eyebrow">GITLAB ANALYTICS</p><h1>{{ route.meta.title }}</h1></div><button class="icon-button logout" title="退出登录" @click="logout"><LogOut :size="18" /><span>退出</span></button></header>
      <RouterView />
    </main>
  </div>
</template>
