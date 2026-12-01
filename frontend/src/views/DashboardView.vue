```vue
<script setup>
import { computed, ref, watch } from 'vue'
import { api, queryString } from '../api.js'
import BaseChart from '../components/BaseChart.vue'

const loading = ref(false)

// 时间筛选
const today = new Date().toISOString().slice(0, 10)
const oneYearAgo = new Date(Date.now() - 365 * 86400000).toISOString().slice(0, 10)
const from = ref(oneYearAgo) // 1年前
const to = ref(today) // 现在

// 统计数据
const data = ref({
  departments: [],
  trend: [],
})

// 部门汇总数据
const departments = computed(() => data.value.departments || [])

// 部门名称
const departmentDescriptions = computed(() =>
  departments.value.map(item => item.departmentDescription || item.departmentName || '未分配部门')
)

// 部门新增代码占比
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
        name: item.departmentDescription || item.departmentName || '未分配部门',
        value: item.additions,
      })),
    },
  ],
}))

// 部门新增、删除、净增对比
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

      return [
        `<strong>${departmentDescriptions.value[index]}</strong>`,
        `新增行数：${item.additions.toLocaleString()}`,
        `删除行数：${item.deletions.toLocaleString()}`,
        `净增行数：${item.netAdditions.toLocaleString()}`,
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
      data: departments.value.map(item => item.additions),
    },
    {
      name: '删除行数',
      type: 'bar',
      stack: 'total',
      data: departments.value.map(item => -item.deletions),
    },
    {
      name: '净增行数',
      type: 'line',
      symbol: 'circle',
      symbolSize: 8,
      data: departments.value.map(item => item.netAdditions),
    },
  ],
}))

// 每日部门新增趋势
const trendOption = computed(() => {
  const dates = [...new Set(
    (data.value.trend || []).map(item => item.date)
  )].sort()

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
            (row.departmentDescription || row.departmentName || '未分配部门') === description &&
            row.date === date
        )

        return item ? item.additions : 0
      }),
    })),
  }
})

// 查询部门统计
async function load() {
  // 校验日期范围
  if (from.value && to.value && from.value > to.value) {
    return
  }

  loading.value = true

  try {
    const filters = {}

    // 默认不传日期，查询全部历史数据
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
      departments: result.departments || [],
      trend: result.trend || [],
    }
  } catch (error) {
    console.error('加载部门统计失败：', error)
  } finally {
    loading.value = false
  }
}

// 重置筛选
function resetFilters() {
  from.value = ''
  to.value = ''
  load()
}

// 点击查询
function search() {
  if (from.value && to.value && from.value > to.value) {
    alert('起始日期不能大于结束日期')
    return
  }

  load()
}

// 页面加载时查询全部历史数据
load()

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

    <div class="chart-card trend-card">
      <div class="chart-title">
        部门每日代码新增趋势
      </div>
      <BaseChart
        :option="trendOption"
        class="department-trend-chart"
      />
    </div>

    <!-- 部门明细 -->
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
              <th>项目数</th>
            </tr>
          </thead>

          <tbody>
            <tr
              v-for="item in departments"
              :key="item.departmentId"
            >
              <td>{{ item.departmentDescription || item.departmentName || '未分配部门' }}</td>
              <td>{{ item.commitCount }}</td>
              <td class="positive">
                {{ item.additions.toLocaleString() }}
              </td>
              <td class="negative">
                {{ item.deletions.toLocaleString() }}
              </td>
              <td>
                {{ item.netAdditions.toLocaleString() }}
              </td>
              <td>{{ item.contributors }}</td>
              <td>{{ item.projectCount }}</td>
            </tr>

            <tr v-if="!departments.length">
              <td colspan="7" class="empty">
                暂无部门贡献数据
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<style scoped>
.department-dashboard {
  display: flex;
  flex-direction: column;
  gap: 16px;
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

.positive {
  color: #409eff;
}

.negative {
  color: #e56b6f;
}

.empty {
  padding: 30px;
  color: #909399;
  text-align: center;
}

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
```