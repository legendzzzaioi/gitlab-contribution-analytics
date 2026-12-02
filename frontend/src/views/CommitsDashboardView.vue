<script setup>
import { computed, ref, onMounted, onBeforeUnmount, nextTick } from 'vue'
import {
  ChevronLeft,
  ChevronRight,
  ChevronDown,
  Search,
  Users,
  Activity,
  GitCommitHorizontal,
  FolderGit2,
  X,
} from 'lucide-vue-next'
import { api, queryString } from '../api.js'
import FilterBar from '../components/FilterBar.vue'
import BaseChart from '../components/BaseChart.vue'

const loading = ref(false)
const contributorsLoading = ref(false)

const dashboardError = ref('')
const contributorsError = ref('')

// 统一筛选条件
const filters = ref({})

// 仪表板数据
const data = ref({
  topContributors: [],
})

// 贡献者列表
const rows = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = 20

// 当前页搜索
const search = ref('')

// 项目详情弹窗
const activeProjectUser = ref(null)
const projectTooltipStyle = ref({})
const projectTooltipRef = ref(null)

// 贡献者前十
const topTenContributors = computed(() => {
  return (data.value.topContributors || []).slice(0, 10)
})

// 加载仪表板
async function loadDashboard() {
  loading.value = true
  dashboardError.value = ''

  try {
    const res = await api(
      `/dashboard${queryString(filters.value)}`
    )

    data.value = {
      topContributors: res?.topContributors || [],
    }
  } catch (err) {
    dashboardError.value = err.message || '仪表板数据加载失败'
    data.value.topContributors = []
  } finally {
    loading.value = false
  }
}

// 加载贡献者列表
async function loadContributors(next = 1) {
  page.value = next
  contributorsLoading.value = true
  contributorsError.value = ''

  // 切换页码时关闭项目详情
  closeProjectDetails()

  try {
    const response = await api(
      `/contributions${queryString({
        ...filters.value,
        page: page.value,
        pageSize,
      })}`
    )

    rows.value = response?.items || []
    total.value = response?.total || 0
  } catch (err) {
    contributorsError.value = err.message || '贡献者列表加载失败'
    rows.value = []
    total.value = 0
  } finally {
    contributorsLoading.value = false
  }
}

// 筛选条件变化
function applyFilters(nextFilters) {
  filters.value = { ...nextFilters }
  search.value = ''

  closeProjectDetails()

  loadDashboard()
  loadContributors(1)
}

// 当前页搜索
const filteredRows = computed(() => {
  const keyword = search.value.trim().toLowerCase()

  if (!keyword) {
    return rows.value
  }

  return rows.value.filter(item =>
    `${item.name || ''} ${item.email || ''}`
      .toLowerCase()
      .includes(keyword)
  )
})

// 总页数
const pages = computed(() =>
  Math.max(1, Math.ceil(total.value / pageSize))
)

// 净变化
function net(row) {
  return Number(row.additions || 0) - Number(row.deletions || 0)
}

// 数字格式化
function formatNumber(value) {
  return Number(value || 0).toLocaleString('zh-CN')
}

// 日期格式化
function formatDate(value) {
  if (!value) return '—'

  const date = new Date(value)

  if (Number.isNaN(date.getTime())) {
    return '—'
  }

  return date.toLocaleDateString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
  })
}

// 获取贡献者唯一标识
function getProjectUserKey(row) {
  return row.userId ?? row.email
}

// 点击项目数量，展开或关闭详情
async function toggleProjectDetails(row, event) {
  const key = getProjectUserKey(row)

  if (!row.projectDetails?.length) {
    return
  }

  if (activeProjectUser.value === key) {
    closeProjectDetails()
    return
  }

  activeProjectUser.value = key

  await nextTick()

  updateProjectTooltipPosition(event.currentTarget)
}

// 关闭项目详情
function closeProjectDetails() {
  activeProjectUser.value = null
  projectTooltipStyle.value = {}
}

// 更新详情框位置
function updateProjectTooltipPosition(triggerElement) {
  if (!triggerElement) return

  const rect = triggerElement.getBoundingClientRect()

  const tooltipWidth = Math.min(320, window.innerWidth - 24)
  const tooltipHeight = 300

  let left = rect.left
  let top = rect.bottom + 8

  // 防止右侧超出屏幕
  if (left + tooltipWidth > window.innerWidth - 12) {
    left = window.innerWidth - tooltipWidth - 12
  }

  if (left < 12) {
    left = 12
  }

  // 如果下方空间不足，显示在触发位置上方
  if (top + tooltipHeight > window.innerHeight - 12) {
    top = rect.top - tooltipHeight - 8
  }

  if (top < 12) {
    top = Math.max(12, window.innerHeight - tooltipHeight - 12)
  }

  projectTooltipStyle.value = {
    position: 'fixed',
    left: `${left}px`,
    top: `${top}px`,
    width: `${tooltipWidth}px`,
    zIndex: 9999,
  }
}

// 点击页面其他位置关闭
function handleDocumentClick(event) {
  if (!activeProjectUser.value) return

  const tooltip = projectTooltipRef.value

  if (tooltip?.contains(event.target)) {
    return
  }

  if (event.target.closest?.('.dashboard-project-count')) {
    return
  }

  closeProjectDetails()
}

// ESC 关闭详情
function handleKeydown(event) {
  if (event.key === 'Escape') {
    closeProjectDetails()
  }
}

// 页面滚动时关闭详情，但允许详情框内部滚动
function handleViewportScroll(event) {
  // 如果滚动事件来自项目详情框内部，不关闭
  if (projectTooltipRef.value?.contains(event.target)) {
    return
  }

  closeProjectDetails()
}

// 窗口尺寸变化时关闭详情
function handleViewportResize() {
  closeProjectDetails()
}

// 贡献者前十饼图
const pieOption = computed(() => {
  const contributors = topTenContributors.value

  return {
    tooltip: {
      trigger: 'item',
      confine: true,
      formatter(params) {
        const item = contributors[params.dataIndex]
        if (!item) return ''

        return [
          `<strong>${item.name || '未知用户'}</strong>`,
          `新增行数：${formatNumber(item.additions)} 行`,
          `占 Top 10：${params.percent}%`,
          `删除行数：${formatNumber(item.deletions)} 行`,
          `提交次数：${formatNumber(item.commitCount)} 次`,
          `参与项目：${formatNumber(item.projects)} 个`,
        ].join('<br/>')
      },
    },

    legend: {
      type: 'scroll',
      orient: 'vertical',
      right: 8,
      top: 'center',
      itemWidth: 9,
      itemHeight: 9,
      itemGap: 12,
      textStyle: {
        color: '#64748b',
        fontSize: 12,
      },
    },

    series: [
      {
        name: '新增代码行',
        type: 'pie',
        radius: ['42%', '69%'],
        center: ['35%', '50%'],
        avoidLabelOverlap: true,

        itemStyle: {
          borderRadius: 5,
          borderColor: '#fff',
          borderWidth: 2,
        },

        label: {
          show: true,
          formatter: '{d}%',
          color: '#64748b',
          fontSize: 11,
        },

        emphasis: {
          label: {
            show: true,
            fontSize: 14,
            fontWeight: 'bold',
          },
        },

        data: contributors.map(item => ({
          name: item.name || '未知用户',
          value: Number(item.additions || 0),
        })),
      },
    ],
  }
})

// 贡献者新增、删除、净增对比
const peopleOption = computed(() => ({
  tooltip: {
    trigger: 'axis',
    confine: true,
    axisPointer: {
      type: 'shadow',
    },
    formatter(params) {
      if (!params.length) return ''

      const index = params[0].dataIndex
      const item = topTenContributors.value[index]

      if (!item) return ''

      const additions = Number(item.additions || 0)
      const deletions = Number(item.deletions || 0)
      const netAdditions = additions - deletions

      return [
        `<strong>${item.name || '未知用户'}</strong>`,
        `新增行数：${additions.toLocaleString()}`,
        `删除行数：${deletions.toLocaleString()}`,
        `净增行数：${netAdditions.toLocaleString()}`,
        `提交次数：${Number(item.commitCount || 0).toLocaleString()}`,
        `参与项目：${Number(item.projects || 0).toLocaleString()}`,
      ].join('<br/>')
    },
  },

  legend: {
    top: 0,
  },

  grid: {
    left: 65,
    right: 35,
    bottom: 70,
    top: 45,
    containLabel: true,
  },

  xAxis: {
    type: 'category',
    data: topTenContributors.value.map(item => item.name || '未知用户'),
    axisLabel: {
      interval: 0,
      rotate: topTenContributors.value.length > 5 ? 30 : 0,
    },
  },

  yAxis: {
    type: 'value',
    name: '代码行数',
  },

  series: [
    {
      name: '新增行数',
      type: 'bar',
      stack: 'total',
      data: topTenContributors.value.map(item =>
        Number(item.additions || 0)
      ),
    },
    {
      name: '删除行数',
      type: 'bar',
      stack: 'total',
      data: topTenContributors.value.map(item =>
        -Number(item.deletions || 0)
      ),
    },
    {
      name: '净增行数',
      type: 'line',
      symbol: 'circle',
      symbolSize: 8,
      data: topTenContributors.value.map(item =>
        Number(item.additions || 0) - Number(item.deletions || 0)
      ),
    },
  ],
}))

onMounted(() => {
  document.addEventListener('click', handleDocumentClick)
  document.addEventListener('keydown', handleKeydown)

  window.addEventListener('resize', handleViewportResize)
  window.addEventListener('scroll', handleViewportScroll, true)
})

onBeforeUnmount(() => {
  document.removeEventListener('click', handleDocumentClick)
  document.removeEventListener('keydown', handleKeydown)

  window.removeEventListener('resize', handleViewportResize)
  window.removeEventListener('scroll', handleViewportScroll, true)
})
</script>

<template>
  <div class="dashboard-page">
    <!-- 筛选区域 -->
    <section class="dashboard-filter">
      <FilterBar @change="applyFilters" />
    </section>

    <!-- 仪表板错误 -->
    <div v-if="dashboardError" class="dashboard-error">
      {{ dashboardError }}
    </div>

    <!-- 图表区域 -->
    <section class="dashboard-chart-grid">
      <!-- 贡献者饼图 -->
      <article class="dashboard-card">
        <div class="dashboard-card-header">
          <div class="dashboard-card-heading">
            <div class="dashboard-card-icon dashboard-icon-blue">
              <Users :size="18" />
            </div>

            <div>
              <h2>贡献者</h2>
              <p>贡献者新增代码行占比</p>
            </div>
          </div>

          <span class="dashboard-chart-tag">TOP 10</span>
        </div>

        <div class="dashboard-chart-body">
          <div v-if="loading" class="dashboard-chart-state">
            <span class="dashboard-loading-spinner" />
            正在加载图表
          </div>

          <div
            v-else-if="!topTenContributors.length"
            class="dashboard-chart-state"
          >
            <Users :size="24" />
            <span>暂无贡献者数据</span>
          </div>

          <BaseChart
            v-else
            :option="pieOption"
            class="dashboard-chart-instance"
          />
        </div>
      </article>

      <!-- 贡献者柱状图 -->
      <article class="dashboard-card">
        <div class="dashboard-card-header">
          <div class="dashboard-card-heading">
            <div class="dashboard-card-icon dashboard-icon-green">
              <Activity :size="18" />
            </div>

            <div>
              <h2>贡献者新增行排行</h2>
              <p>按照新增代码行数排名</p>
            </div>
          </div>

          <span class="dashboard-chart-tag">TOP 10</span>
        </div>

        <div class="dashboard-chart-body">
          <div v-if="loading" class="dashboard-chart-state">
            <span class="dashboard-loading-spinner" />
            正在加载图表
          </div>

          <div
            v-else-if="!topTenContributors.length"
            class="dashboard-chart-state"
          >
            <Activity :size="24" />
            <span>暂无贡献者数据</span>
          </div>

          <BaseChart
            v-else
            :option="peopleOption"
            class="dashboard-chart-instance"
          />
        </div>
      </article>
    </section>

    <!-- 贡献者列表 -->
    <section class="dashboard-card dashboard-table-card">
      <div class="dashboard-table-header">
        <div class="dashboard-table-title">
          <div class="dashboard-card-icon dashboard-icon-purple">
            <GitCommitHorizontal :size="18" />
          </div>

          <div>
            <h2>贡献者列表</h2>
            <p>每位贡献者按邮箱归并统计</p>
          </div>
        </div>

        <div class="dashboard-table-tools">
          <label class="dashboard-search">
            <Search :size="16" />
            <input
              v-model="search"
              placeholder="搜索姓名或邮箱"
            />
          </label>

          <span class="dashboard-count">
            共 {{ formatNumber(total) }} 位
          </span>
        </div>
      </div>

      <!-- 列表错误 -->
      <div
        v-if="contributorsError"
        class="dashboard-error dashboard-table-error"
      >
        {{ contributorsError }}
      </div>

      <!-- 表格 -->
      <div class="dashboard-table-scroll">
        <table class="dashboard-table">
          <thead>
            <tr>
              <th>贡献者</th>
              <th>覆盖项目</th>
              <th>提交次数</th>
              <th>新增代码行</th>
              <th>删除代码行</th>
              <th>净变化</th>
              <th>最近提交</th>
            </tr>
          </thead>

          <tbody>
            <tr v-if="contributorsLoading">
              <td colspan="7">
                <div class="dashboard-table-state">
                  <span class="dashboard-loading-spinner" />
                  正在加载数据…
                </div>
              </td>
            </tr>

            <tr
              v-else
              v-for="(row, index) in filteredRows"
              :key="row.email || index"
            >
              <td>
                <div class="dashboard-person">
                  <div class="dashboard-avatar">
                    {{ row.name?.slice(0, 1) || '?' }}
                  </div>

                  <div class="dashboard-person-info">
                    <strong>{{ row.name || '未知用户' }}</strong>
                    <span>{{ row.email }}</span>
                  </div>
                </div>
              </td>

              <!-- 覆盖项目 -->
              <td>
                <button
                  v-if="row.projectDetails?.length"
                  type="button"
                  class="dashboard-project-count has-project-details"
                  :class="{
                    'is-active': activeProjectUser === getProjectUserKey(row)
                  }"
                  @click.stop="toggleProjectDetails(row, $event)"
                >
                  <FolderGit2 :size="14" />
                  {{ formatNumber(row.projects) }} 个
                  <ChevronDown
                    :size="13"
                    class="dashboard-project-count-arrow"
                    :class="{
                      'is-rotated': activeProjectUser === getProjectUserKey(row)
                    }"
                  />
                </button>

                <span v-else class="dashboard-project-count">
                  <FolderGit2 :size="14" />
                  {{ formatNumber(row.projects) }}
                </span>
              </td>

              <td class="dashboard-number">
                {{ formatNumber(row.commitCount) }}
              </td>

              <td>
                <span class="dashboard-positive">
                  +{{ formatNumber(row.additions) }}
                </span>
              </td>

              <td>
                <span class="dashboard-negative">
                  −{{ formatNumber(row.deletions) }}
                </span>
              </td>

              <td>
                <span
                  :class="net(row) >= 0
                    ? 'dashboard-positive'
                    : 'dashboard-negative'"
                >
                  {{ net(row) >= 0 ? '+' : '' }}{{ formatNumber(net(row)) }}
                </span>
              </td>

              <td class="dashboard-date">
                {{ formatDate(row.lastCommit) }}
              </td>
            </tr>

            <tr v-if="!contributorsLoading && !filteredRows.length">
              <td colspan="7">
                <div class="dashboard-table-state">
                  <Users :size="22" />
                  <span>
                    {{ search ? '没有匹配的贡献者' : '当前条件下暂无贡献者数据' }}
                  </span>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- 分页 -->
      <footer class="dashboard-pagination">
        <span class="dashboard-pagination-info">
          共 {{ formatNumber(total) }} 位贡献者，
          第 {{ page }} / {{ pages }} 页
        </span>

        <div class="dashboard-pagination-actions">
          <button
            class="dashboard-page-button"
            :disabled="page <= 1 || contributorsLoading"
            @click="loadContributors(page - 1)"
          >
            <ChevronLeft :size="16" />
            上一页
          </button>

          <button
            class="dashboard-page-button"
            :disabled="page >= pages || contributorsLoading"
            @click="loadContributors(page + 1)"
          >
            下一页
            <ChevronRight :size="16" />
          </button>
        </div>
      </footer>
    </section>

    <!-- 指标说明 -->
    <div class="dashboard-footnote">
      <Activity :size="14" />
      新增/删除代码行来自 GitLab Commit Stats，是代码变更规模信号，不等同于个人绩效。
    </div>

    <!-- 项目详情弹窗：Teleport 到 body，避免表格 overflow 裁剪 -->
    <Teleport to="body">
      <div
        v-if="activeProjectUser"
        ref="projectTooltipRef"
        class="dashboard-project-tooltip"
        :style="projectTooltipStyle"
        @click.stop
      >
        <template
          v-for="row in rows"
          :key="getProjectUserKey(row)"
        >
          <template
            v-if="getProjectUserKey(row) === activeProjectUser"
          >
            <div class="dashboard-project-tooltip-header">
              <div class="dashboard-project-tooltip-heading">
                <FolderGit2 :size="15" />
                <span>参与项目</span>
                <span class="dashboard-project-tooltip-count">
                  {{ row.projectDetails?.length || 0 }} 个
                </span>
              </div>

              <button
                type="button"
                class="dashboard-project-tooltip-close"
                title="关闭"
                @click="closeProjectDetails"
              >
                <X :size="16" />
              </button>
            </div>

            <div
              v-if="row.projectDetails?.length"
              class="dashboard-project-tooltip-list"
            >
              <a
                v-for="project in row.projectDetails"
                :key="project.projectId"
                :href="project.webUrl || undefined"
                :target="project.webUrl ? '_blank' : undefined"
                :rel="project.webUrl ? 'noopener noreferrer' : undefined"
                class="dashboard-project-tooltip-item"
                :class="{ 'is-disabled': !project.webUrl }"
              >
                <div class="dashboard-project-tooltip-name">
                  <FolderGit2 :size="14" />
                  <span>{{ project.name || '未命名项目' }}</span>
                </div>

                <div class="dashboard-project-tooltip-description">
                  {{ project.description || '暂无项目描述' }}
                </div>

                <div class="dashboard-project-tooltip-group">
                  {{ project.path || '暂无项目路径' }}
                </div>
              </a>
            </div>

            <div v-else class="dashboard-project-tooltip-empty">
              暂无项目明细
            </div>
          </template>
        </template>
      </div>
    </Teleport>
  </div>
</template>

<style scoped>
/* =========================
   页面基础
========================= */

.dashboard-page {
  --dashboard-ink: #17243b;
  --dashboard-muted: #77849a;
  --dashboard-line: #e7ebf2;
  --dashboard-surface: #ffffff;
  --dashboard-canvas: #f6f8fc;
  --dashboard-brand: #426de0;
  --dashboard-green: #168b78;
  --dashboard-orange: #d97745;
  --dashboard-purple: #8065d8;

  display: flex;
  flex-direction: column;
  gap: 20px;
  min-width: 0;
  color: var(--dashboard-ink);
  font-family: Manrope, "Microsoft YaHei", sans-serif;
}

.dashboard-page *,
.dashboard-page *::before,
.dashboard-page *::after {
  box-sizing: border-box;
}

.dashboard-page h1,
.dashboard-page h2,
.dashboard-page h3,
.dashboard-page p {
  margin: 0;
}

/* =========================
   页面标题
========================= */

.dashboard-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
  min-width: 0;
}

.dashboard-eyebrow {
  margin-bottom: 6px;
  color: #8491a7;
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 1.6px;
}

.dashboard-title {
  color: var(--dashboard-ink);
  font-size: 25px;
  font-weight: 800;
  letter-spacing: -0.8px;
}

.dashboard-description {
  margin-top: 7px !important;
  color: var(--dashboard-muted);
  font-size: 12px;
  line-height: 1.6;
}

.dashboard-header-status {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  border: 1px solid var(--dashboard-line);
  border-radius: 20px;
  background: #fff;
  color: #68768e;
  font-size: 11px;
}

.dashboard-status-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: #22a783;
  box-shadow: 0 0 0 4px #22a78318;
}

.dashboard-status-dot.is-loading {
  background: #e3a23d;
  box-shadow: 0 0 0 4px #e3a23d20;
}

/* =========================
   筛选区域
========================= */

.dashboard-filter {
  min-width: 0;
}

/* =========================
   图表区域
========================= */

.dashboard-chart-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
  min-width: 0;
}

.dashboard-card {
  min-width: 0;
  overflow: hidden;
  border: 1px solid var(--dashboard-line);
  border-radius: 12px;
  background: var(--dashboard-surface);
  box-shadow: 0 4px 16px rgba(25, 45, 80, 0.035);
}

.dashboard-card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 17px 18px 10px;
}

.dashboard-card-heading,
.dashboard-table-title {
  display: flex;
  align-items: center;
  gap: 11px;
  min-width: 0;
}

.dashboard-card-icon {
  display: grid;
  width: 36px;
  height: 36px;
  flex: 0 0 36px;
  place-items: center;
  border-radius: 10px;
}

.dashboard-icon-blue {
  color: #416ee0;
  background: #edf2ff;
}

.dashboard-icon-green {
  color: #168b78;
  background: #e8f7f2;
}

.dashboard-icon-purple {
  color: #8065d8;
  background: #f1edff;
}

.dashboard-card-heading h2,
.dashboard-table-title h2 {
  color: var(--dashboard-ink);
  font-size: 14px;
  font-weight: 800;
  letter-spacing: -0.2px;
}

.dashboard-card-heading p,
.dashboard-table-title p {
  margin-top: 5px !important;
  color: #8a96a9;
  font-size: 11px;
}

.dashboard-chart-tag {
  flex-shrink: 0;
  padding: 3px 8px;
  border-radius: 4px;
  background: #eff6ff;
  color: #3b82f6;
  font-size: 11px;
  font-weight: 600;
}

.dashboard-chart-body {
  position: relative;
  min-width: 0;
  height: 320px;
  padding: 0 10px 8px;
}

.dashboard-chart-instance {
  width: 100%;
  height: 100%;
}

.dashboard-chart-state {
  display: flex;
  height: 100%;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 12px;
  color: #9aa5b6;
  font-size: 12px;
}

/* =========================
   加载动画
========================= */

.dashboard-loading-spinner {
  display: inline-block;
  width: 18px;
  height: 18px;
  border: 2px solid #e5eaf2;
  border-top-color: var(--dashboard-brand);
  border-radius: 50%;
  animation: dashboard-spin 0.8s linear infinite;
}

@keyframes dashboard-spin {
  to {
    transform: rotate(360deg);
  }
}

/* =========================
   贡献者列表
========================= */

.dashboard-table-card {
  min-width: 0;
}

.dashboard-table-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 17px 19px;
}

.dashboard-table-tools {
  display: flex;
  align-items: center;
  gap: 12px;
}

.dashboard-search {
  display: flex;
  width: 220px;
  height: 36px;
  align-items: center;
  gap: 8px;
  padding: 0 10px;
  border: 1px solid #e0e6ef;
  border-radius: 7px;
  background: #fff;
  color: #8491a5;
  transition: border-color 0.18s, box-shadow 0.18s;
}

.dashboard-search:focus-within {
  border-color: #7695eb;
  box-shadow: 0 0 0 3px #426de018;
}

.dashboard-search input {
  width: 100%;
  min-width: 0;
  height: 100%;
  padding: 0;
  border: 0;
  outline: none;
  background: transparent;
  box-shadow: none;
  color: var(--dashboard-ink);
  font: inherit;
  font-size: 11px;
}

.dashboard-search input::placeholder {
  color: #a0aabb;
}

.dashboard-count {
  flex-shrink: 0;
  color: #8793a7;
  font-size: 11px;
}

.dashboard-table-scroll {
  width: 100%;
  overflow-x: auto;
}

.dashboard-table {
  width: 100%;
  border-collapse: collapse;
  text-align: left;
  white-space: nowrap;
}

.dashboard-table th {
  height: 42px;
  padding: 0 19px;
  background: #f8f9fc;
  color: #7c899e;
  font-size: 10px;
  font-weight: 700;
  letter-spacing: 0.25px;
}

.dashboard-table td {
  height: 61px;
  padding: 9px 19px;
  border-top: 1px solid #eef1f5;
  color: #3d4a60;
  font-size: 12px;
}

.dashboard-table tbody tr {
  transition: background 0.15s;
}

.dashboard-table tbody tr:hover {
  background: #fafbfe;
}

.dashboard-person {
  display: flex;
  align-items: center;
  gap: 10px;
}

.dashboard-avatar {
  display: grid;
  width: 32px;
  height: 32px;
  flex: 0 0 32px;
  place-items: center;
  border-radius: 50%;
  background: #eaf0ff;
  color: #4268d1;
  font-size: 12px;
  font-weight: 800;
}

.dashboard-person-info {
  display: grid;
  min-width: 0;
  gap: 4px;
}

.dashboard-person-info strong {
  color: #29374e;
  font-size: 12px;
  font-weight: 700;
}

.dashboard-person-info span {
  color: #8a96a9;
  font-size: 10px;
}

/* =========================
   覆盖项目
========================= */

.dashboard-project-count {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 0;
  border: 0;
  background: transparent;
  color: #426de0;
  font-family: inherit;
  font-size: 12px;
  cursor: default;
  transition: color 0.18s;
}

.dashboard-project-count.has-project-details {
  cursor: pointer;
}

.dashboard-project-count.has-project-details:hover,
.dashboard-project-count.is-active {
  color: #315fcf;
}

.dashboard-project-count-arrow {
  flex-shrink: 0;
  transition: transform 0.18s;
}

.dashboard-project-count-arrow.is-rotated {
  transform: rotate(180deg);
}

/* =========================
   项目详情弹窗
   使用 Teleport，避免被表格裁剪
========================= */

.dashboard-project-tooltip {
  padding: 12px;
  border: 1px solid #e4e9f2;
  border-radius: 10px;
  background: #fff;
  box-shadow: 0 10px 32px rgba(30, 45, 75, 0.18);
  color: #34435c;
  white-space: normal;
}

.dashboard-project-tooltip-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding-bottom: 10px;
  border-bottom: 1px solid #edf0f5;
}

.dashboard-project-tooltip-heading {
  display: flex;
  align-items: center;
  gap: 7px;
  color: #34435c;
  font-size: 12px;
  font-weight: 700;
}

.dashboard-project-tooltip-heading svg {
  color: #426de0;
}

.dashboard-project-tooltip-count {
  color: #8a96a9;
  font-size: 11px;
  font-weight: 400;
}

.dashboard-project-tooltip-close {
  display: grid;
  width: 26px;
  height: 26px;
  flex-shrink: 0;
  place-items: center;
  padding: 0;
  border: 0;
  border-radius: 6px;
  background: #f3f5f9;
  color: #77849a;
  cursor: pointer;
}

.dashboard-project-tooltip-close:hover {
  background: #e9edf5;
  color: #34435c;
}

.dashboard-project-tooltip-list {
  display: flex;
  max-height: 260px;
  flex-direction: column;
  gap: 3px;
  margin-top: 7px;
  overflow-y: auto;
}

.dashboard-project-tooltip-item {
  display: block;
  padding: 9px;
  border-radius: 6px;
  color: inherit;
  text-decoration: none;
  transition: background 0.15s;
}

.dashboard-project-tooltip-item:hover {
  background: #f3f6fc;
}

.dashboard-project-tooltip-name {
  display: flex;
  align-items: center;
  gap: 7px;
  color: #426de0;
  font-size: 12px;
  font-weight: 600;
}

.dashboard-project-tooltip-name svg {
  flex-shrink: 0;
}

.dashboard-project-tooltip-name span {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.dashboard-project-tooltip-description {
  margin-top: 5px;
  padding-left: 21px;
  overflow: hidden;
  color: #68768e;
  font-size: 11px;
  line-height: 1.5;
  text-overflow: ellipsis;
}

.dashboard-project-tooltip-group {
  margin-top: 5px;
  padding-left: 21px;
  color: #929db0;
  font-size: 10px;
}

.dashboard-project-tooltip-item.is-disabled {
  cursor: default;
}

.dashboard-project-tooltip-empty {
  padding: 18px 8px;
  color: #929db0;
  font-size: 11px;
  text-align: center;
}

/* =========================
   数字
========================= */

.dashboard-number {
  color: #46546a !important;
  font-variant-numeric: tabular-nums;
}

.dashboard-positive,
.dashboard-negative {
  font-family: "DM Mono", monospace;
  font-size: 11px;
  font-weight: 500;
  font-variant-numeric: tabular-nums;
}

.dashboard-positive {
  color: var(--dashboard-green);
}

.dashboard-negative {
  color: var(--dashboard-orange);
}

.dashboard-date {
  color: #7d899c !important;
  font-size: 11px !important;
  font-variant-numeric: tabular-nums;
}

/* =========================
   表格空状态
========================= */

.dashboard-table-state {
  display: flex;
  min-height: 125px;
  align-items: center;
  justify-content: center;
  gap: 10px;
  color: #98a3b4;
  font-size: 12px;
}

/* =========================
   分页
========================= */

.dashboard-pagination {
  display: flex;
  min-height: 60px;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 10px 19px;
  border-top: 1px solid #edf0f5;
}

.dashboard-pagination-info {
  color: #8591a4;
  font-size: 11px;
}

.dashboard-pagination-actions {
  display: flex;
  gap: 7px;
}

.dashboard-page-button {
  display: inline-flex;
  min-height: 32px;
  align-items: center;
  justify-content: center;
  gap: 5px;
  padding: 0 10px;
  border: 1px solid #dfe5ee;
  border-radius: 6px;
  background: #fff;
  color: #53627a;
  font-family: inherit;
  font-size: 11px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.18s;
}

.dashboard-page-button:hover:not(:disabled) {
  border-color: #9eafd4;
  color: #315fcf;
  background: #f8faff;
}

.dashboard-page-button:disabled {
  cursor: not-allowed;
  opacity: 0.45;
}

/* =========================
   错误提示和说明
========================= */

.dashboard-error {
  padding: 10px 13px;
  border: 1px solid #f4d4d4;
  border-radius: 7px;
  background: #fff4f4;
  color: #ae4242;
  font-size: 12px;
}

.dashboard-table-error {
  margin: 0 19px 12px;
}

.dashboard-footnote {
  display: flex;
  align-items: center;
  gap: 7px;
  padding: 0 3px;
  color: #8793a7;
  font-size: 10px;
  line-height: 1.6;
}

.dashboard-footnote svg {
  flex-shrink: 0;
  color: #7890ce;
}

/* =========================
   响应式布局
========================= */

@media (max-width: 1100px) {
  .dashboard-chart-grid {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 780px) {
  .dashboard-header {
    align-items: flex-start;
  }

  .dashboard-header-status {
    margin-top: 4px;
  }

  .dashboard-table-header {
    align-items: flex-start;
    flex-direction: column;
  }

  .dashboard-table-tools {
    width: 100%;
    justify-content: space-between;
  }

  .dashboard-search {
    width: min(260px, 70%);
  }
}

@media (max-width: 520px) {
  .dashboard-page {
    gap: 14px;
  }

  .dashboard-title {
    font-size: 22px;
  }

  .dashboard-description {
    max-width: 260px;
    font-size: 11px;
  }

  .dashboard-header-status {
    padding: 6px 8px;
    font-size: 10px;
  }

  .dashboard-card-header {
    padding: 14px 13px 8px;
  }

  .dashboard-chart-body {
    height: 290px;
    padding: 0 4px 6px;
  }

  .dashboard-table-header {
    padding: 14px 13px;
  }

  .dashboard-table th,
  .dashboard-table td {
    padding-right: 13px;
    padding-left: 13px;
  }

  .dashboard-pagination {
    padding: 10px 13px;
  }

  .dashboard-pagination-info {
    display: none;
  }

  .dashboard-pagination-actions {
    width: 100%;
    justify-content: flex-end;
  }

  .dashboard-footnote {
    align-items: flex-start;
  }
}

@media (prefers-reduced-motion: reduce) {
  .dashboard-page *,
  .dashboard-page *::before,
  .dashboard-page *::after {
    animation: none !important;
    transition: none !important;
  }
}
</style>