
<script setup>
import { computed, ref } from 'vue'
import {
  ChevronLeft,
  ChevronRight,
  Search,
  FolderGit2,
  ChevronDown,
  Activity,
  PieChart,
  Users,
} from 'lucide-vue-next'
import { api, queryString } from '../api.js'
import FilterBar from '../components/FilterBar.vue'
import BaseChart from '../components/BaseChart.vue'
import StatCard from '../components/StatCard.vue'

// ==================== 基础状态 ====================

const rows = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = 20

const filters = ref({})
const search = ref('')

const loading = ref(false)
const chartLoading = ref(false)
const summaryLoading = ref(false)

const error = ref('')
const chartError = ref('')
const summaryError = ref('')

const activeContributor = ref(null)

// ==================== 统计数据 ====================

const summary = ref({
  commits: 0,
  additions: 0,
  deletions: 0,
  contributors: 0,
  projects: 0,
})

// ==================== 图表数据 ====================

const topAdditions = ref([])
const topChanges = ref([])

// ==================== 通用工具函数 ====================

function formatNumber(value) {
  return Number(value || 0).toLocaleString('zh-CN')
}

function net(row) {
  return Number(row?.additions || 0) - Number(row?.deletions || 0)
}

function totalChanges(row) {
  return Number(row?.additions || 0) + Number(row?.deletions || 0)
}

function formatDate(value) {
  if (!value) return '—'

  const date = new Date(value)

  if (Number.isNaN(date.getTime())) {
    return '—'
  }

  return date.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  })
}

// ==================== 加载统计数据 ====================

async function loadSummary() {
  summaryLoading.value = true
  summaryError.value = ''

  try {
    const response = await api(
      `/dashboard${queryString(filters.value)}`
    )

    summary.value = {
      commits: response?.summary?.commits || 0,
      additions: response?.summary?.additions || 0,
      deletions: response?.summary?.deletions || 0,
      contributors: response?.summary?.contributors || 0,
      projects: response?.summary?.projects || 0,
    }
  } catch (err) {
    summaryError.value = err.message || '统计数据加载失败'

    summary.value = {
      commits: 0,
      additions: 0,
      deletions: 0,
      contributors: 0,
      projects: 0,
    }
  } finally {
    summaryLoading.value = false
  }
}

// ==================== 加载项目贡献列表 ====================

async function load(next = 1) {
  page.value = next
  loading.value = true
  error.value = ''
  activeContributor.value = null

  try {
    const response = await api(
      `/project-contributions${queryString({
        ...filters.value,
        page: page.value,
        pageSize,
      })}`
    )

    rows.value = response?.items || []
    total.value = response?.total || 0

    const maxPage = Math.max(1, Math.ceil(total.value / pageSize))

    if (page.value > maxPage) {
      return load(maxPage)
    }
  } catch (err) {
    error.value = err.message || '项目贡献数据加载失败'
    rows.value = []
    total.value = 0
  } finally {
    loading.value = false
  }
}

// ==================== 加载项目 Top 10 图表 ====================

async function loadTopProjects() {
  chartLoading.value = true
  chartError.value = ''

  try {
    const response = await api(
      `/dashboard/projects/top${queryString(filters.value)}`
    )

    topAdditions.value = response?.topAdditions || []
    topChanges.value = response?.topChanges || []
  } catch (err) {
    chartError.value = err.message || '项目排行榜加载失败'
    topAdditions.value = []
    topChanges.value = []
  } finally {
    chartLoading.value = false
  }
}

// ==================== 筛选条件 ====================

function apply(nextFilters) {
  filters.value = { ...nextFilters }
  search.value = ''

  load(1)
  loadTopProjects()
  loadSummary()
}

// ==================== 列表搜索 ====================

const filteredRows = computed(() => {
  const keyword = search.value.trim().toLowerCase()

  if (!keyword) {
    return rows.value
  }

  return rows.value.filter(item => {
    const content = [
      item.name,
      item.path,
      item.groupName,
    ].join(' ').toLowerCase()

    return content.includes(keyword)
  })
})

const pages = computed(() =>
  Math.max(1, Math.ceil(total.value / pageSize))
)

// ==================== 项目新增代码占比饼图 ====================

const additionsOption = computed(() => ({
  tooltip: {
    trigger: 'item',
    confine: true,
    formatter: params => {
      const item = topAdditions.value[params.dataIndex]

      if (!item) return ''

      return [
        `<strong>${params.name}</strong>`,
        '描述：' + (item.description || ''),
        `新增代码：${formatNumber(item.additions)} 行`,
        `占 Top 10：${params.percent}%`,
      ].join('<br/>')
    },
  },

  legend: {
    bottom: 0,
    left: 'center',
    type: 'scroll',
    textStyle: {
      color: '#64748b',
      fontSize: 12,
    },
  },

  series: [
    {
      name: '新增代码',
      type: 'pie',
      radius: ['40%', '68%'],
      center: ['50%', '45%'],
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
        fontSize: 12,
      },

      emphasis: {
        label: {
          show: true,
          fontSize: 15,
          fontWeight: 'bold',
        },
      },

      data: topAdditions.value.map(item => ({
        name: item.name,
        value: Number(item.additions || 0),
      })),
    },
  ],
}))

// ==================== 项目代码变更 Top 10 柱状图 ====================
const changesOption = computed(() => {
  const data = topChanges.value

  return {
    tooltip: {
      trigger: 'axis',
      confine: true,
      axisPointer: {
        type: 'shadow',
      },

      formatter(params) {
        if (!params.length) return ''

        const item = data[params[0].dataIndex]
        if (!item) return ''

        const additions = Number(item.additions || 0)
        const deletions = Number(item.deletions || 0)
        const netChanges = additions - deletions

        return [
          `<strong>${item.name || '未知项目'}</strong>`,
          '描述：' + (item.description || ''),
          `新增代码：<span style="color:#5070dd">${formatNumber(additions)}</span> 行`,
          `删除代码：<span style="color:#b6d634">${formatNumber(deletions)}</span> 行`,
          `净增代码：<span style="color:#505372">${formatNumber(netChanges)}</span> 行`,
        ].join('<br/>')
      },
    },

    legend: {
      top: 0,
      left: 'center',
      itemWidth: 18,
      itemHeight: 12,
      itemGap: 16,
      textStyle: {
        color: '#60616a',
        fontSize: 12,
      },
    },

    grid: {
      left: 65,
      right: 35,
      bottom: 70,
      top: 55,
      containLabel: true,
    },

    xAxis: {
      type: 'category',
      data: data.map(item => item.name || '未知项目'),

      axisLabel: {
        color: '#60616a',
        fontSize: 12,
        interval: 0,
        rotate: data.length > 5 ? 30 : 0,
      },

      axisTick: {
        show: false,
      },

      axisLine: {
        lineStyle: {
          color: '#d9dee6',
        },
      },
    },

    yAxis: {
      type: 'value',
      name: '代码行数',
      nameTextStyle: {
        color: '#60616a',
        fontSize: 12,
      },

      axisLabel: {
        color: '#60616a',
        fontSize: 12,
        formatter: value => formatNumber(value),
      },

      splitLine: {
        lineStyle: {
          color: '#d9dee6',
        },
      },
    },

    series: [
      {
        name: '新增代码',
        type: 'bar',
        stack: 'total',
        data: data.map(item => Number(item.additions || 0)),
        itemStyle: {
          color: '#5070dd',
        },
      },
      {
        name: '删除代码',
        type: 'bar',
        stack: 'total',
        data: data.map(item => -Number(item.deletions || 0)),
        itemStyle: {
          color: '#b6d634',
        },
      },
      {
        name: '净增代码',
        type: 'line',
        data: data.map(item => net(item)),
        symbol: 'circle',
        symbolSize: 8,
        lineStyle: {
          color: '#505372',
          width: 2.5,
        },
        itemStyle: {
          color: '#505372',
        },
      },
    ],
  }
})

// ==================== 贡献者列表 ====================

function getContributorNames(row) {
  if (!row?.contributorNames) {
    return []
  }

  return String(row.contributorNames)
    .split('、')
    .map(item => {
      const name = item.trim()
      const separatorIndex = name.indexOf(':')

      // 兼容旧数据格式
      if (separatorIndex === -1) {
        return name
      }

      // 去掉用户 ID，只展示姓名
      return name.substring(separatorIndex + 1)
    })
    .filter(Boolean)
}
</script>

<template>
  <div class="project-page">
    <!-- 时间筛选 -->
    <section class="dashboard-filter">
      <FilterBar @change="apply" />
    </section>

    <!-- 统计卡片 -->
    <section
      class="stat-grid"
      :aria-busy="summaryLoading"
    >
      <StatCard
        label="提交次数"
        :value="summary.commits"
        note="所有分支，已排除合并提交"
      />

      <StatCard
        label="新增代码行"
        :value="summary.additions"
        suffix="行"
        tone="green"
        note="提交统计的 additions 汇总"
      />

      <StatCard
        label="删除代码行"
        :value="summary.deletions"
        suffix="行"
        tone="orange"
        note="提交统计的 deletions 汇总"
      />

      <StatCard
        label="项目数"
        :value="summary.projects"
        tone="purple"
        :note="`${summary.contributors} 个贡献者`"
      />
    </section>

    <div v-if="summaryError" class="dashboard-error">
      {{ summaryError }}
    </div>

    <!-- 项目 Top 10 图表 -->
    <section class="chart-grid">
      <!-- 项目新增代码占比 -->
      <article class="dashboard-card">
        <div class="dashboard-card-header">
          <div class="dashboard-card-heading">
            <div class="dashboard-card-icon dashboard-icon-blue">
              <PieChart :size="18" />
            </div>

            <div>
              <h2>项目新增代码行</h2>
              <p>项目新增代码行数占比</p>
            </div>
          </div>

          <span class="dashboard-chart-tag">TOP 10</span>
        </div>

        <div class="dashboard-chart-body">
          <div v-if="chartLoading" class="dashboard-chart-state">
            正在加载图表…
          </div>

          <div
            v-else-if="!topAdditions.length"
            class="dashboard-chart-state"
          >
            暂无项目数据
          </div>

          <BaseChart
            v-else
            :option="additionsOption"
            class="dashboard-chart-instance"
          />
        </div>
      </article>

      <!-- 项目代码变更排行 -->
      <article class="dashboard-card">
        <div class="dashboard-card-header">
          <div class="dashboard-card-heading">
            <div class="dashboard-card-icon dashboard-icon-green">
              <Activity :size="18" />
            </div>

            <div>
              <h2>项目新增行代码排行</h2>
              <p>按新增与删除代码总量排名</p>
            </div>
          </div>

          <span class="dashboard-chart-tag">TOP 10</span>
        </div>

        <div class="dashboard-chart-body">
          <div v-if="chartLoading" class="dashboard-chart-state">
            正在加载图表…
          </div>

          <div
            v-else-if="!topChanges.length"
            class="dashboard-chart-state"
          >
            暂无项目数据
          </div>

          <BaseChart
            v-else
            :option="changesOption"
            class="dashboard-chart-instance"
          />
        </div>
      </article>
    </section>

    <div v-if="chartError" class="dashboard-error">
      {{ chartError }}
    </div>

    <!-- 项目贡献列表 -->
    <section class="dashboard-card table-panel">
      <div class="dashboard-table-header">
        <div class="dashboard-table-title">
          <div class="dashboard-card-icon dashboard-icon-purple">
            <FolderGit2 :size="18" />
          </div>

          <div>
            <h2>项目贡献</h2>
            <p>按项目汇总提交次数、代码变更和贡献人数。默认统计全部历史数据。</p>
          </div>
        </div>

        <div class="table-tools">
          <label class="dashboard-search">
            <Search :size="16" />

            <input
              v-model="search"
              placeholder="搜索项目名称、路径或群组"
            />
          </label>

          <span class="dashboard-count">
            {{ formatNumber(total) }} 个项目
          </span>
        </div>
      </div>

      <div v-if="error" class="dashboard-error table-error">
        {{ error }}
      </div>

      <div class="dashboard-table-scroll">
        <table class="dashboard-table">
          <thead>
            <tr>
              <th>项目</th>
              <th>所属群组</th>
              <th>提交次数</th>
              <th>贡献者数</th>
              <th>新增行</th>
              <th>删除行</th>
              <th>净变化</th>
              <th>最近提交</th>
            </tr>
          </thead>

          <tbody>
            <tr v-if="loading">
              <td colspan="8">
                <div class="dashboard-table-state">
                  正在加载数据…
                </div>
              </td>
            </tr>

            <tr
              v-else
              v-for="row in filteredRows"
              :key="row.projectId"
            >
              <!-- 项目信息 -->
              <td>
                <div class="dashboard-person">
                  <div class="dashboard-avatar project-avatar">
                    <FolderGit2 :size="16" />
                  </div>

                  <div class="dashboard-person-info">
                    <a
                      v-if="row.webUrl"
                      :href="row.webUrl"
                      target="_blank"
                      rel="noopener noreferrer"
                      class="text-link"
                    >
                      {{ row.name }}
                    </a>

                    <strong v-else>
                      {{ row.name }}
                    </strong>

                    <span>{{ row.description }}</span>
                  </div>
                </div>
              </td>

              <!-- 所属群组 -->
              <td>
                {{ row.groupName || '未分组' }}
              </td>

              <!-- 提交次数 -->
              <td class="dashboard-number">
                {{ formatNumber(row.commitCount) }}
              </td>

              <!-- 贡献者人数及悬浮列表 -->
              <td>
                <div
                  class="department-contributor-hover"
                  @mouseenter="activeContributor = row.projectId"
                  @mouseleave="activeContributor = null"
                >
                  <span
                    class="department-contributor-count"
                    :class="{
                      'is-disabled': !getContributorNames(row).length
                    }"
                  >
                    <Users :size="14" />
                    {{ formatNumber(row.contributors) }} 人

                    <ChevronDown
                      v-if="getContributorNames(row).length"
                      :size="13"
                    />
                  </span>

                  <div
                    v-if="
                      activeContributor === row.projectId &&
                      getContributorNames(row).length
                    "
                    class="department-contributor-popover"
                  >
                    <div class="department-popover-header">
                      <strong>项目贡献者</strong>

                      <span>
                        {{ formatNumber(row.contributors) }} 人
                      </span>
                    </div>

                    <div class="department-contributor-list">
                      <span
                        v-for="(name, index) in getContributorNames(row)"
                        :key="`${row.projectId}-${index}`"
                        class="department-contributor-tag"
                      >
                        <span class="department-contributor-avatar">
                          {{ name.slice(0, 1) }}
                        </span>

                        {{ name }}
                      </span>
                    </div>
                  </div>
                </div>
              </td>

              <!-- 新增行 -->
              <td>
                <span class="dashboard-positive">
                  +{{ formatNumber(row.additions) }}
                </span>
              </td>

              <!-- 删除行 -->
              <td>
                <span class="dashboard-negative">
                  −{{ formatNumber(row.deletions) }}
                </span>
              </td>

              <!-- 净变化 -->
              <td>
                <span
                  :class="net(row) >= 0
                    ? 'dashboard-positive'
                    : 'dashboard-negative'"
                >
                  {{ net(row) >= 0 ? '+' : '' }}{{ formatNumber(net(row)) }}
                </span>
              </td>

              <!-- 最近提交 -->
              <td class="dashboard-date">
                {{ formatDate(row.lastCommit) }}
              </td>
            </tr>

            <tr v-if="!loading && !filteredRows.length">
              <td colspan="8">
                <div class="dashboard-table-state">
                  当前条件下没有项目数据。
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- 分页 -->
      <footer class="dashboard-pagination">
        <span class="dashboard-pagination-info">
          共 {{ formatNumber(total) }} 个项目，
          第 {{ page }} / {{ pages }} 页
        </span>

        <div class="dashboard-pagination-actions">
          <button
            class="dashboard-page-button"
            :disabled="page <= 1 || loading"
            @click="load(page - 1)"
          >
            <ChevronLeft :size="16" />
            上一页
          </button>

          <button
            class="dashboard-page-button"
            :disabled="page >= pages || loading"
            @click="load(page + 1)"
          >
            下一页
            <ChevronRight :size="16" />
          </button>
        </div>
      </footer>
    </section>
  </div>
</template>

<style scoped>
/* =========================
   页面基础
========================= */

.project-page {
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

.project-page *,
.project-page *::before,
.project-page *::after {
  box-sizing: border-box;
}

.project-page h1,
.project-page h2,
.project-page h3,
.project-page p {
  margin: 0;
}

/* =========================
   统计卡片
========================= */

.project-page .stat-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 16px;
  min-width: 0;
}

/* =========================
   图表卡片
========================= */

.chart-grid {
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
  margin-top: 5px;
  color: #8a96a9;
  font-size: 11px;
  line-height: 1.6;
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
  align-items: center;
  justify-content: center;
  color: #9aa5b6;
  font-size: 12px;
}

/* =========================
   错误提示
========================= */

.dashboard-error {
  padding: 10px 13px;
  border: 1px solid #f4d4d4;
  border-radius: 7px;
  background: #fff4f4;
  color: #ae4242;
  font-size: 12px;
}

.table-error {
  margin: 0 19px 12px;
}

/* =========================
   表格区域
========================= */

.table-panel {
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
  width: 240px;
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

.project-avatar {
  border-radius: 9px;
}

.dashboard-person-info {
  display: grid;
  min-width: 0;
  gap: 4px;
}

.dashboard-person-info strong,
.dashboard-person-info a {
  color: #29374e;
  font-size: 12px;
  font-weight: 700;
}

.dashboard-person-info span {
  color: #8a96a9;
  font-size: 10px;
}

.text-link {
  text-decoration: none;
}

.text-link:hover {
  color: var(--dashboard-brand);
}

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
   贡献者悬浮列表
========================= */

.department-contributor-hover {
  position: relative;
  display: inline-block;
}

.department-contributor-count {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: #426de0;
  cursor: pointer;
  font-weight: 500;
  white-space: nowrap;
}

.department-contributor-count:hover {
  color: #315fcf;
}

.department-contributor-count.is-disabled {
  color: #606266;
  cursor: default;
}

.department-contributor-popover {
  position: absolute;
  z-index: 100;
  top: calc(100% + 10px);
  left: 50%;
  transform: translateX(-50%);
  width: 280px;
  max-width: min(280px, 80vw);
  padding: 14px;
  border: 1px solid #e7ebf2;
  border-radius: 12px;
  background: #fff;
  box-shadow: 0 8px 28px rgba(0, 0, 0, 0.12);
  white-space: normal;
}

.department-popover-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 12px;
  font-size: 13px;
}

.department-popover-header strong {
  color: #34435c;
}

.department-popover-header span {
  color: #6b7280;
  font-size: 12px;
}

.department-contributor-list {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.department-contributor-tag {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 5px 9px;
  border-radius: 20px;
  background: #f3f4f6;
  color: #374151;
  font-size: 12px;
}

.department-contributor-avatar {
  display: inline-flex;
  width: 21px;
  height: 21px;
  flex: 0 0 21px;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  background: #dbeafe;
  color: #2563eb;
  font-size: 11px;
  font-weight: 600;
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
   响应式布局
========================= */

@media (max-width: 1180px) {
  .project-page .stat-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 900px) {
  .chart-grid {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 780px) {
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

@media (max-width: 640px) {
  .project-page {
    gap: 14px;
  }

  .project-page .stat-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 10px;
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

  .department-contributor-popover {
    left: auto;
    right: 0;
    transform: none;
  }
}

@media (max-width: 420px) {
  .project-page .stat-grid {
    grid-template-columns: 1fr;
  }
}

@media (prefers-reduced-motion: reduce) {
  .project-page *,
  .project-page *::before,
  .project-page *::after {
    animation: none !important;
    transition: none !important;
  }
}
</style>
