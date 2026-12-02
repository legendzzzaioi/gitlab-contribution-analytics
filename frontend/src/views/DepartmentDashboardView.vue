
<script setup>
import {
  computed,
  ref,
  onMounted,
  onBeforeUnmount,
  nextTick,
} from 'vue'
import {
  Users,
  FolderGit2,
  ChevronDown,
  X,
} from 'lucide-vue-next'
import { api, queryString } from '../api.js'
import BaseChart from '../components/BaseChart.vue'

const loading = ref(false)
const error = ref('')

// 时间筛选
const today = new Date().toISOString().slice(0, 10)
const oneYearAgo = new Date(
  Date.now() - 365 * 86400000
).toISOString().slice(0, 10)

const from = ref(oneYearAgo)
const to = ref(today)

// 统计数据
const data = ref({
  departments: [],
  trend: [],
})

const departments = computed(() => data.value.departments || [])

// 贡献者悬浮详情
const activeContributorDepartment = ref(null)

// 项目详情弹窗
const activeDepartmentProject = ref(null)
const departmentProjectTooltipRef = ref(null)
const departmentProjectTooltipStyle = ref({})

// ==================== 基础方法 ====================

function formatNumber(value) {
  return Number(value || 0).toLocaleString('zh-CN')
}

const departmentDescriptions = computed(() =>
  departments.value.map(item =>
    item.departmentDescription ||
    item.departmentName ||
    '未分配部门'
  )
)

function getDepartmentKey(item) {
  return item.departmentId ??
    item.departmentName ??
    item.departmentDescription
}

// ==================== 贡献者明细 ====================

function getDepartmentContributorNames(item) {
  if (!item?.contributorNames) {
    return []
  }

  return String(item.contributorNames)
    .split('、')
    .map(value => {
      const name = value.trim()
      const separatorIndex = name.indexOf(':')

      return separatorIndex === -1
        ? name
        : name.substring(separatorIndex + 1)
    })
    .filter(Boolean)
}

// ==================== 项目明细 ====================

async function toggleDepartmentProjectDetails(item, event) {
  if (!item.projectDetails?.length) {
    return
  }

  // 必须在 await 前保存触发元素
  const triggerElement = event.currentTarget
  const key = getDepartmentKey(item)

  if (
    activeDepartmentProject.value &&
    getDepartmentKey(activeDepartmentProject.value) === key
  ) {
    closeDepartmentProjectDetails()
    return
  }

  activeDepartmentProject.value = item

  await nextTick()

  updateDepartmentProjectTooltipPosition(triggerElement)
}

function closeDepartmentProjectDetails() {
  activeDepartmentProject.value = null
  departmentProjectTooltipStyle.value = {}
}

function updateDepartmentProjectTooltipPosition(triggerElement) {
  if (!triggerElement) return

  const rect = triggerElement.getBoundingClientRect()

  const tooltipWidth = Math.min(320, window.innerWidth - 24)
  const tooltipHeight = 300

  let left = rect.left
  let top = rect.bottom + 8

  if (left + tooltipWidth > window.innerWidth - 12) {
    left = window.innerWidth - tooltipWidth - 12
  }

  if (left < 12) {
    left = 12
  }

  if (top + tooltipHeight > window.innerHeight - 12) {
    top = rect.top - tooltipHeight - 8
  }

  if (top < 12) {
    top = Math.max(12, window.innerHeight - tooltipHeight - 12)
  }

  departmentProjectTooltipStyle.value = {
    position: 'fixed',
    left: `${left}px`,
    top: `${top}px`,
    width: `${tooltipWidth}px`,
    zIndex: 9999,
  }
}

function handleDocumentClick(event) {
  if (!activeDepartmentProject.value) return

  if (departmentProjectTooltipRef.value?.contains(event.target)) {
    return
  }

  if (event.target.closest?.('.department-project-count')) {
    return
  }

  closeDepartmentProjectDetails()
}

function handleKeydown(event) {
  if (event.key === 'Escape') {
    closeDepartmentProjectDetails()
  }
}

function handleViewportScroll(event) {
  if (departmentProjectTooltipRef.value?.contains(event.target)) {
    return
  }

  closeDepartmentProjectDetails()
}

function handleViewportResize() {
  closeDepartmentProjectDetails()
}

// ==================== 部门新增代码占比 ====================

const pieOption = computed(() => ({
  tooltip: {
    trigger: 'item',
    confine: true,
    formatter: '{b}<br/>新增代码：{c}<br/>占比：{d}%',
  },

  legend: {
    bottom: 0,
    type: 'scroll',
  },

  series: [
    {
      name: '代码新增',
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
        formatter: '{b}\n{d}%',
      },

      data: departments.value.map(item => ({
        name:
          item.departmentDescription ||
          item.departmentName ||
          '未分配部门',
        value: Number(item.additions || 0),
      })),
    },
  ],
}))

// ==================== 部门新增、删除、净增对比 ====================

const barOption = computed(() => ({
  tooltip: {
    trigger: 'axis',
    confine: true,
    axisPointer: {
      type: 'shadow',
    },

    formatter(params) {
      if (!params.length) return ''

      const index = params[0].dataIndex
      const item = departments.value[index]

      if (!item) return ''

      const additions = Number(item.additions || 0)
      const deletions = Number(item.deletions || 0)
      const netAdditions = additions - deletions

      return [
        `<strong>${departmentDescriptions.value[index]}</strong>`,
        `新增行数：${formatNumber(additions)}`,
        `删除行数：${formatNumber(deletions)}`,
        `净增行数：${formatNumber(netAdditions)}`,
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
    data: departmentDescriptions.value,

    axisLabel: {
      interval: 0,
      rotate: departmentDescriptions.value.length > 5 ? 30 : 0,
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
      data: departments.value.map(item =>
        Number(item.additions || 0)
      ),
    },
    {
      name: '删除行数',
      type: 'bar',
      stack: 'total',
      data: departments.value.map(item =>
        -Number(item.deletions || 0)
      ),
    },
    {
      name: '净增行数',
      type: 'line',
      symbol: 'circle',
      symbolSize: 8,
      data: departments.value.map(item =>
        Number(item.netAdditions ?? (
          Number(item.additions || 0) -
          Number(item.deletions || 0)
        ))
      ),
    },
  ],
}))

// ==================== 每日部门新增趋势 ====================

const trendOption = computed(() => {
  const dates = [
    ...new Set(
      (data.value.trend || []).map(item => item.date)
    ),
  ].sort()

  return {
    tooltip: {
      trigger: 'axis',
      confine: true,
    },

    legend: {
      top: 0,
      type: 'scroll',
    },

    grid: {
      left: 60,
      right: 25,
      bottom: 35,
      top: 45,
      containLabel: true,
    },

    xAxis: {
      type: 'category',
      boundaryGap: false,
      data: dates,
    },

    yAxis: {
      type: 'value',
      name: '新增行数',
    },

    series: departmentDescriptions.value.map(description => ({
      name: description,
      type: 'line',
      smooth: true,
      symbol: 'none',

      data: dates.map(date => {
        const item = data.value.trend.find(
          row =>
            (
              row.departmentDescription ||
              row.departmentName ||
              '未分配部门'
            ) === description &&
            row.date === date
        )

        return item ? Number(item.additions || 0) : 0
      }),
    })),
  }
})

// ==================== 查询部门统计 ====================

async function load() {
  if (from.value && to.value && from.value > to.value) {
    error.value = '起始日期不能大于结束日期'
    return
  }

  loading.value = true
  error.value = ''

  closeDepartmentProjectDetails()
  activeContributorDepartment.value = null

  try {
    const filters = {}

    if (from.value) {
      filters.from = from.value
    }

    if (to.value) {
      filters.to = to.value
    }

    const result = await api(
      `/dashboard/departments${queryString(filters)}`
    )

    data.value = {
      departments: result?.departments || [],
      trend: result?.trend || [],
    }
  } catch (err) {
    error.value = err.message || '加载部门统计失败'

    data.value = {
      departments: [],
      trend: [],
    }
  } finally {
    loading.value = false
  }
}

function resetFilters() {
  from.value = ''
  to.value = ''
  load()
}

function search() {
  load()
}

// 页面生命周期
onMounted(() => {
  document.addEventListener('click', handleDocumentClick)
  document.addEventListener('keydown', handleKeydown)

  window.addEventListener('resize', handleViewportResize)
  window.addEventListener('scroll', handleViewportScroll, true)

  load()
})

onBeforeUnmount(() => {
  document.removeEventListener('click', handleDocumentClick)
  document.removeEventListener('keydown', handleKeydown)

  window.removeEventListener('resize', handleViewportResize)
  window.removeEventListener('scroll', handleViewportScroll, true)
})

defineExpose({
  load,
})
</script>

<template>
  <div class="department-dashboard">
    <!-- 标题和筛选 -->
    <div class="section-header">
      <div>
        <h3>部门代码贡献</h3>
        <p>按照 GitLab 群组层级统计各部门代码贡献情况</p>
      </div>

      <span v-if="loading" class="loading-text">
        加载中...
      </span>
    </div>

    <!-- 时间筛选 -->
    <div class="filter-bar">
      <div class="filter-item">
        <label>开始日期</label>
        <input
          v-model="from"
          type="date"
          :max="to || undefined"
        />
      </div>

      <span class="date-separator">至</span>

      <div class="filter-item">
        <label>结束日期</label>
        <input
          v-model="to"
          type="date"
          :min="from || undefined"
        />
      </div>

      <button
        class="search-button"
        :disabled="loading"
        @click="search"
      >
        查询
      </button>

      <button
        class="reset-button"
        :disabled="loading"
        @click="resetFilters"
      >
        重置
      </button>

      <span class="filter-hint">
        默认统计近一年数据
      </span>
    </div>

    <!-- 错误提示 -->
    <div v-if="error" class="department-error">
      {{ error }}
    </div>

    <!-- 图表 -->
    <div class="chart-grid">
      <div class="chart-card">
        <div class="chart-title">
          部门代码新增占比
        </div>

        <BaseChart
          :option="pieOption"
          class="department-chart"
        />
      </div>

      <div class="chart-card">
        <div class="chart-title">
          部门代码新增、删除及净增
        </div>

        <BaseChart
          :option="barOption"
          class="department-chart"
        />
      </div>
    </div>

    <!-- 每日趋势 -->
    <div class="chart-card trend-card">
      <div class="chart-title">
        部门每日代码新增趋势
      </div>

      <BaseChart
        :option="trendOption"
        class="department-trend-chart"
      />
    </div>

    <!-- 部门明细：恢复原来的简单卡片布局 -->
    <div class="chart-card table-card">
      <div class="chart-title">
        部门贡献明细
      </div>

      <div class="table-wrapper">
        <table>
          <thead>
            <tr>
              <th>部门</th>
              <th>提交数</th>
              <th>新增行数</th>
              <th>删除行数</th>
              <th>净增行数</th>
              <th>贡献者</th>
              <th>项目</th>
            </tr>
          </thead>

          <tbody>
            <tr v-if="loading">
              <td colspan="7" class="empty">
                正在加载部门数据...
              </td>
            </tr>

            <tr
              v-else
              v-for="item in departments"
              :key="getDepartmentKey(item)"
            >
              <td class="department-name">
                {{ item.departmentDescription || item.departmentName || '未分配部门' }}
              </td>

              <td>
                {{ formatNumber(item.commitCount) }}
              </td>

              <td class="positive">
                +{{ formatNumber(item.additions) }}
              </td>

              <td class="negative">
                −{{ formatNumber(item.deletions) }}
              </td>

              <td>
                <span
                  :class="Number(item.netAdditions ?? (
                    Number(item.additions || 0) -
                    Number(item.deletions || 0)
                  )) >= 0 ? 'positive' : 'negative'"
                >
                  {{
                    formatNumber(
                      item.netAdditions ?? (
                        Number(item.additions || 0) -
                        Number(item.deletions || 0)
                      )
                    )
                  }}
                </span>
              </td>

              <!-- 贡献者悬浮姓名 -->
              <td>
                <div
                  class="department-contributor-hover"
                  @mouseenter="activeContributorDepartment = getDepartmentKey(item)"
                  @mouseleave="activeContributorDepartment = null"
                >
                  <span
                    class="department-contributor-count"
                    :class="{
                      'is-disabled': !getDepartmentContributorNames(item).length
                    }"
                  >
                    <Users :size="14" />
                    {{ formatNumber(item.contributors) }} 人

                    <ChevronDown
                      v-if="getDepartmentContributorNames(item).length"
                      :size="13"
                    />
                  </span>

                  <div
                    v-if="
                      activeContributorDepartment === getDepartmentKey(item) &&
                      getDepartmentContributorNames(item).length
                    "
                    class="department-contributor-popover"
                  >
                    <div class="department-popover-header">
                      <strong>部门贡献者</strong>
                      <span>
                        {{ formatNumber(item.contributors) }} 人
                      </span>
                    </div>

                    <div class="department-contributor-list">
                      <span
                        v-for="(name, index) in getDepartmentContributorNames(item)"
                        :key="`${getDepartmentKey(item)}-${index}`"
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

              <!-- 项目点击详情 -->
              <td>
                <button
                  v-if="item.projectDetails?.length"
                  type="button"
                  class="department-project-count"
                  :class="{
                    'is-active':
                      activeDepartmentProject &&
                      getDepartmentKey(activeDepartmentProject) === getDepartmentKey(item)
                  }"
                  @click.stop="toggleDepartmentProjectDetails(item, $event)"
                >
                  <FolderGit2 :size="14" />
                  {{ formatNumber(item.projectCount) }} 个
                  <ChevronDown :size="13" />
                </button>

                <span
                  v-else
                  class="department-project-count is-disabled"
                >
                  <FolderGit2 :size="14" />
                  {{ formatNumber(item.projectCount) }} 个
                </span>
              </td>
            </tr>

            <tr v-if="!loading && !departments.length">
              <td colspan="7" class="empty">
                暂无部门贡献数据
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- 项目详情弹窗 -->
    <Teleport to="body">
      <div
        v-if="activeDepartmentProject"
        ref="departmentProjectTooltipRef"
        class="department-project-tooltip"
        :style="departmentProjectTooltipStyle"
        @click.stop
      >
        <div class="department-project-tooltip-header">
          <div class="department-project-tooltip-heading">
            <FolderGit2 :size="15" />
            <span>部门项目</span>

            <span class="department-project-tooltip-count">
              {{ activeDepartmentProject.projectDetails?.length || 0 }} 个
            </span>
          </div>

          <button
            type="button"
            class="department-project-tooltip-close"
            title="关闭"
            @click="closeDepartmentProjectDetails"
          >
            <X :size="16" />
          </button>
        </div>

        <div
          v-if="activeDepartmentProject.projectDetails?.length"
          class="department-project-tooltip-list"
        >
          <a
            v-for="project in activeDepartmentProject.projectDetails"
            :key="project.projectId"
            :href="project.webUrl || undefined"
            :target="project.webUrl ? '_blank' : undefined"
            :rel="project.webUrl ? 'noopener noreferrer' : undefined"
            class="department-project-tooltip-item"
            :class="{ 'is-disabled': !project.webUrl }"
          >
            <div class="department-project-tooltip-name">
              <FolderGit2 :size="14" />
              <span>
                {{ project.name || '未命名项目' }}
              </span>
            </div>

            <div class="department-project-tooltip-description">
              {{ project.description || '暂无项目描述' }}
            </div>

            <div class="department-project-tooltip-group">
              {{ project.path || '暂无项目路径' }}
            </div>
          </a>
        </div>

        <div v-else class="department-project-tooltip-empty">
          暂无项目明细
        </div>
      </div>
    </Teleport>
  </div>
</template>

<style scoped>
.department-dashboard {
  display: flex;
  flex-direction: column;
  gap: 16px;
  min-width: 0;
}

.section-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.section-header h3 {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
}

.section-header p {
  margin: 6px 0 0;
  color: #909399;
  font-size: 12px;
}

.loading-text {
  color: #909399;
  font-size: 12px;
}

.filter-bar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px;
  padding: 14px 16px;
  border: 1px solid #ebeef5;
  border-radius: 8px;
  background: #fff;
}

.filter-item {
  display: flex;
  align-items: center;
  gap: 8px;
}

.filter-item label {
  color: #606266;
  font-size: 13px;
  white-space: nowrap;
}

.filter-item input {
  width: 150px;
  height: 34px;
  padding: 0 10px;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  color: #606266;
  background: #fff;
  outline: none;
}

.filter-item input:focus {
  border-color: #409eff;
}

.date-separator {
  color: #909399;
  font-size: 13px;
}

.search-button,
.reset-button {
  height: 34px;
  padding: 0 18px;
  border-radius: 4px;
  cursor: pointer;
  font-size: 13px;
}

.search-button {
  border: 1px solid #409eff;
  color: #fff;
  background: #409eff;
}

.search-button:hover {
  background: #66b1ff;
}

.reset-button {
  border: 1px solid #dcdfe6;
  color: #606266;
  background: #fff;
}

.reset-button:hover {
  border-color: #409eff;
  color: #409eff;
}

.search-button:disabled,
.reset-button:disabled {
  cursor: not-allowed;
  opacity: 0.6;
}

.filter-hint {
  color: #909399;
  font-size: 12px;
}

.department-error {
  padding: 10px 13px;
  border: 1px solid #f4d4d4;
  border-radius: 7px;
  background: #fff4f4;
  color: #ae4242;
  font-size: 12px;
}

.chart-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
}

.chart-card {
  min-width: 0;
  padding: 16px;
  border: 1px solid #ebeef5;
  border-radius: 8px;
  background: #fff;
}

.chart-title {
  margin-bottom: 12px;
  font-size: 14px;
  font-weight: 600;
}

.department-chart {
  height: 320px;
}

.department-trend-chart {
  height: 320px;
}

/* 部门明细表：完全沿用参考页面的卡片和表格样式 */

.table-card {
  overflow: visible;
}

.table-wrapper {
  overflow-x: auto;
}

table {
  width: 100%;
  border-collapse: collapse;
  font-size: 13px;
  white-space: nowrap;
}

th,
td {
  padding: 12px 10px;
  border-bottom: 1px solid #ebeef5;
  text-align: left;
}

th {
  color: #606266;
  font-weight: 600;
  background: #fafafa;
}

td {
  color: #606266;
}

tbody tr:hover {
  background: #fafcff;
}

.department-name {
  color: #303133;
  font-weight: 600;
}

.positive {
  color: #168b78;
}

.negative {
  color: #e56b6f;
}

.empty {
  padding: 30px;
  color: #909399;
  text-align: center;
}

/* 贡献者悬浮列表 */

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

/* 项目数量 */

.department-project-count {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 0;
  border: 0;
  background: transparent;
  color: #426de0;
  font: inherit;
  font-size: 13px;
  cursor: pointer;
  white-space: nowrap;
}

.department-project-count:hover,
.department-project-count.is-active {
  color: #315fcf;
}

.department-project-count.is-disabled {
  color: #606266;
  cursor: default;
}

/* 项目详情弹窗 */

.department-project-tooltip {
  box-sizing: border-box;
  max-height: 320px;
  padding: 13px;
  overflow: hidden;
  border: 1px solid #e7ebf2;
  border-radius: 10px;
  background: #fff;
  box-shadow: 0 10px 32px rgba(30, 45, 75, 0.18);
  color: #34435c;
  white-space: normal;
}

.department-project-tooltip-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding-bottom: 10px;
  border-bottom: 1px solid #edf0f5;
}

.department-project-tooltip-heading {
  display: flex;
  align-items: center;
  gap: 7px;
  color: #34435c;
  font-size: 12px;
  font-weight: 700;
}

.department-project-tooltip-heading svg {
  color: #426de0;
}

.department-project-tooltip-count {
  color: #8a96a9;
  font-size: 11px;
  font-weight: 400;
}

.department-project-tooltip-close {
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

.department-project-tooltip-close:hover {
  background: #e9edf5;
  color: #34435c;
}

.department-project-tooltip-list {
  display: flex;
  max-height: 260px;
  flex-direction: column;
  gap: 3px;
  margin-top: 7px;
  overflow-y: auto;
}

.department-project-tooltip-item {
  display: block;
  padding: 9px;
  border-radius: 6px;
  color: inherit;
  text-decoration: none;
  transition: background 0.15s;
}

.department-project-tooltip-item:hover {
  background: #f3f6fc;
}

.department-project-tooltip-name {
  display: flex;
  align-items: center;
  gap: 7px;
  color: #426de0;
  font-size: 12px;
  font-weight: 600;
}

.department-project-tooltip-name svg {
  flex-shrink: 0;
}

.department-project-tooltip-name span {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.department-project-tooltip-description {
  margin-top: 5px;
  padding-left: 21px;
  overflow: hidden;
  color: #68768e;
  font-size: 11px;
  line-height: 1.5;
  text-overflow: ellipsis;
}

.department-project-tooltip-group {
  margin-top: 5px;
  padding-left: 21px;
  color: #929db0;
  font-size: 10px;
}

.department-project-tooltip-empty {
  padding: 18px 8px;
  color: #929db0;
  font-size: 11px;
  text-align: center;
}

/* 响应式 */

@media (max-width: 900px) {
  .chart-grid {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 600px) {
  .filter-bar {
    align-items: flex-start;
  }

  .filter-item {
    width: 100%;
    justify-content: space-between;
  }

  .filter-item input {
    flex: 1;
  }
}
</style>
