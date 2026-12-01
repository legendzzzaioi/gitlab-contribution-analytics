
<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import {
  Building2,
  Check,
  CheckCircle2,
  ChevronDown,
  ChevronRight,
  CircleAlert,
  FolderTree,
  KeyRound,
  Link2,
  Plus,
  RefreshCw,
  Save,
  Search,
  ShieldCheck,
  TestTube2,
  Trash2,
  UsersRound,
  X,
} from 'lucide-vue-next'
import { api } from '../api'

const form = reactive({
  gitlabUrl: '',
  gitlabToken: '',
  rootGroupIds: '',
  syncCron: '0 */12 * * *',
})

// GitLab 配置
const tokenConfigured = ref(false)
const maskedToken = ref('')
const loading = ref(false)
const testing = ref(false)
const settingsMessage = ref('')
const settingsError = ref('')

// 贡献者与邮箱别名
const users = ref([])
const aliases = ref({})
const aliasesLoading = ref(false)
const aliasInput = reactive({})
const aliasMessage = ref('')
const aliasError = ref('')

// 部门归属管理
const groups = ref([])
const departmentLoading = ref(false)
const departmentSaving = ref(false)
const departmentMessage = ref('')
const departmentError = ref('')

const selectedDepartmentGroupId = ref('')
const groupSearch = ref('')
const groupPickerOpen = ref(false)

// 已标记的部门群组
const departmentGroups = computed(() =>
  groups.value.filter(group => group.isDepartment),
)

// 部门取消标记弹窗
const departmentDialog = ref(false)
const pendingRemoveGroup = ref(null)

// 群组统计
const departmentStats = computed(() => ({
  departments: departmentGroups.value.length,
  total: groups.value.length,
  inherited: groups.value.filter(group => getGroupStatus(group).type === 'inherited').length,
  selectable: groups.value.filter(group => getGroupStatus(group).type === 'available').length,
}))

// 根据 GitLab ID 查找群组
const groupByGitLabId = computed(() => {
  const map = new Map()
  for (const group of groups.value) {
    map.set(Number(group.gitlabId), group)
  }
  return map
})

// 获取某个群组的所有祖先
function getAncestors(group) {
  const result = []
  const visited = new Set()
  let parentId = Number(group.parentGitlabId || 0)

  while (parentId) {
    if (visited.has(parentId)) break
    visited.add(parentId)

    const parent = groupByGitLabId.value.get(parentId)
    if (!parent) break

    result.push(parent)
    parentId = Number(parent.parentGitlabId || 0)
  }

  return result
}

// 判断 target 是否是 group 的后代
function isDescendantOf(target, group) {
  const visited = new Set()
  let parentId = Number(target.parentGitlabId || 0)
  const targetGitLabId = Number(group.gitlabId)

  while (parentId) {
    if (parentId === targetGitLabId) return true
    if (visited.has(parentId)) break
    visited.add(parentId)

    const parent = groupByGitLabId.value.get(parentId)
    if (!parent) break

    parentId = Number(parent.parentGitlabId || 0)
  }

  return false
}

// 找出当前群组所属的已标记部门
function getInheritedDepartment(group) {
  return getAncestors(group).find(parent => parent.isDepartment) || null
}

// 判断当前群组是否有已经标记的下级部门
function getMarkedDescendant(group) {
  return groups.value.find(item =>
    item.isDepartment && isDescendantOf(item, group),
  ) || null
}

// 获取群组状态
function getGroupStatus(group) {
  if (group.isDepartment) {
    return {
      type: 'marked',
      label: '已标记部门',
      department: group,
    }
  }

  const inheritedDepartment = getInheritedDepartment(group)
  if (inheritedDepartment) {
    return {
      type: 'inherited',
      label: '继承部门',
      department: inheritedDepartment,
    }
  }

  const markedDescendant = getMarkedDescendant(group)
  if (markedDescendant) {
    return {
      type: 'blocked',
      label: '下级已有部门',
      department: markedDescendant,
    }
  }

  return {
    type: 'available',
    label: '可设置',
    department: null,
  }
}

// 可供选择的群组
const availableDepartmentGroups = computed(() =>
  groups.value.filter(group =>
    getGroupStatus(group).type === 'available',
  ),
)

// 搜索群组
const filteredGroups = computed(() => {
  const keyword = groupSearch.value.trim().toLowerCase()

  const result = groups.value.filter(group => {
    if (!keyword) return true

    return [
      group.name,
      group.fullPath,
      String(group.gitlabId),
    ].some(value => String(value || '').toLowerCase().includes(keyword))
  })

  return result.sort((a, b) =>
    String(a.fullPath || a.name).localeCompare(
      String(b.fullPath || b.name),
    ),
  )
})

const selectedGroup = computed(() =>
  groups.value.find(
    group => String(group.id) === String(selectedDepartmentGroupId.value),
  ) || null,
)

// 选择群组
function chooseGroup(group) {
  if (getGroupStatus(group).type !== 'available') return

  selectedDepartmentGroupId.value = String(group.id)
  groupSearch.value = group.fullPath || group.name
  groupPickerOpen.value = false
  departmentError.value = ''
}

// 清除选择
function clearSelectedGroup() {
  selectedDepartmentGroupId.value = ''
  groupSearch.value = ''
}

// 加载设置
async function loadSettings() {
  try {
    const data = await api('/settings')
    form.gitlabUrl = data.gitlabUrl || ''
    form.rootGroupIds = data.rootGroupIds || ''
    form.syncCron = data.syncCron || '0 */12 * * *'
    tokenConfigured.value = data.tokenConfigured
    maskedToken.value = data.maskedToken || ''
  } catch (err) {
    settingsError.value = err.message
  }
}

// 加载用户数据
async function loadUsers() {
  aliasesLoading.value = true
  aliasError.value = ''

  try {
    const data = await api('/users')
    users.value = data.items || []
    aliases.value = data.aliases || {}
  } catch (err) {
    aliasError.value = err.message
  } finally {
    aliasesLoading.value = false
  }
}

// 加载全部层级群组
async function loadGroups() {
  departmentLoading.value = true
  departmentError.value = ''

  try {
    const data = await api('/groups/all')

    if (Array.isArray(data)) {
      groups.value = data
    } else {
      groups.value = data.items || data.groups || []
    }

    // 如果当前选择的群组已经不符合条件，清空选择
    if (selectedGroup.value &&
        getGroupStatus(selectedGroup.value).type !== 'available') {
      clearSelectedGroup()
    }
  } catch (err) {
    departmentError.value = `加载群组失败：${err.message}`
  } finally {
    departmentLoading.value = false
  }
}

// 测试配置
async function test() {
  testing.value = true
  settingsMessage.value = ''
  settingsError.value = ''

  try {
    const result = await api('/settings/test', {
      method: 'POST',
      body: JSON.stringify(form),
    })
    settingsMessage.value = result.message || 'GitLab 连接成功。'
  } catch (err) {
    settingsError.value = err.message
  } finally {
    testing.value = false
  }
}

// 保存配置
async function save() {
  loading.value = true
  settingsMessage.value = ''
  settingsError.value = ''

  try {
    const result = await api('/settings', {
      method: 'PUT',
      body: JSON.stringify(form),
    })

    form.gitlabToken = ''
    tokenConfigured.value = result.tokenConfigured
    maskedToken.value = result.maskedToken
    settingsMessage.value = '配置已保存，同步计划已更新。'
  } catch (err) {
    settingsError.value = err.message
  } finally {
    loading.value = false
  }
}

// 添加邮箱别名
async function addAlias(user) {
  const email = String(aliasInput[user.id] || '').trim()
  if (!email) {
    aliasError.value = '请输入邮箱地址。'
    return
  }

  aliasError.value = ''
  aliasMessage.value = ''

  try {
    await api(`/users/${user.id}/aliases`, {
      method: 'POST',
      body: JSON.stringify({ email }),
    })

    aliasInput[user.id] = ''
    await loadUsers()
    aliasMessage.value = '邮箱别名已保存，历史提交已重新归属。'
  } catch (err) {
    aliasError.value = err.message
  }
}

// 删除邮箱别名
async function removeAlias(alias) {
  aliasError.value = ''
  aliasMessage.value = ''

  try {
    await api(`/aliases/${alias.id}`, {
      method: 'DELETE',
    })

    await loadUsers()
    aliasMessage.value = '邮箱别名已删除。'
  } catch (err) {
    aliasError.value = err.message
  }
}

// 标记部门群组
async function updateDepartment() {
  const group = selectedGroup.value

  if (!group) {
    departmentError.value = '请先选择一个可设置的群组。'
    return
  }

  // 前端再次检查，避免过期数据导致重复提交
  if (getGroupStatus(group).type !== 'available') {
    departmentError.value = '该群组已不符合标记条件，请刷新群组列表。'
    return
  }

  departmentSaving.value = true
  departmentMessage.value = ''
  departmentError.value = ''

  try {
    const result = await api(`/groups/${group.id}/department`, {
      method: 'PUT',
      body: JSON.stringify({ isDepartment: true }),
    })

    if (result.item) {
      const index = groups.value.findIndex(
        item => Number(item.id) === Number(result.item.id),
      )

      if (index !== -1) {
        groups.value[index] = result.item
      } else {
        await loadGroups()
      }
    } else {
      group.isDepartment = true
    }

    departmentMessage.value = result.message || '部门标记设置成功。'
    clearSelectedGroup()
    groupPickerOpen.value = false
  } catch (err) {
    departmentError.value = err.message
  } finally {
    departmentSaving.value = false
  }
}

// 取消部门标记
function removeDepartment(group) {
  pendingRemoveGroup.value = group
  departmentDialog.value = true
}

// 关闭部门取消标记弹窗
function closeDepartmentDialog() {
  if (departmentSaving.value) return

  departmentDialog.value = false
  pendingRemoveGroup.value = null
}

// 确认取消部门标记
async function confirmRemoveDepartment() {
  const group = pendingRemoveGroup.value
  if (!group || departmentSaving.value) return

  departmentSaving.value = true
  departmentMessage.value = ''
  departmentError.value = ''

  try {
    const result = await api(`/groups/${group.id}/department`, {
      method: 'PUT',
      body: JSON.stringify({ isDepartment: false }),
    })

    if (result.item) {
      const index = groups.value.findIndex(
        item => Number(item.id) === Number(result.item.id),
      )

      if (index !== -1) {
        groups.value[index] = result.item
      }
    } else {
      group.isDepartment = false
    }

    departmentMessage.value = result.message || '部门标记已取消。'
    departmentDialog.value = false
    pendingRemoveGroup.value = null
  } catch (err) {
    departmentError.value = err.message
  } finally {
    departmentSaving.value = false
  }
}

// 初始化
onMounted(async () => {
  await Promise.all([
    loadSettings(),
    loadUsers(),
    loadGroups(),
  ])
})
</script>

<template>
  <div class="settings-grid">
    <!-- GitLab 连接 -->
    <section class="panel settings-panel">
      <div class="panel-head">
        <div>
          <h2>GitLab 连接</h2>
          <p>配置 GitLab 服务地址、访问令牌和数据同步计划。</p>
        </div>
        <Link2 :size="19" />
      </div>

      <form class="form-grid" @submit.prevent="save">
        <label>
          GitLab 地址
          <input
            v-model="form.gitlabUrl"
            type="url"
            placeholder="https://gitlab.company.com"
            required
          />
        </label>

        <label>
          访问令牌
          <span v-if="tokenConfigured" class="label-note">
            已保存：{{ maskedToken }}；留空则不修改
          </span>
          <div class="input-icon">
            <KeyRound :size="17" />
            <input
              v-model="form.gitlabToken"
              type="password"
              placeholder="glpat-… 或项目访问令牌"
              autocomplete="new-password"
            />
          </div>
        </label>

        <label>
          根群组 ID
          <span class="label-note">
            可选。留空同步 Token 可见的全部顶级群组及其子组；
            填写多个 ID 时用逗号分隔。
          </span>
          <input
            v-model="form.rootGroupIds"
            placeholder="留空同步全部，或例如：123, 456"
          />
        </label>

        <label>
          同步计划（Cron）
          <span class="label-note">
            标准 5 段格式，如每 12 小时：0 */12 * * *
          </span>
          <input
            v-model="form.syncCron"
            placeholder="0 */12 * * *"
            required
          />
        </label>

        <div class="form-actions">
          <button
            class="button secondary"
            type="button"
            :disabled="testing"
            @click="test"
          >
            <TestTube2 :size="16" />
            {{ testing ? '正在连接…' : '测试连接' }}
          </button>

          <button
            class="button primary"
            type="submit"
            :disabled="loading"
          >
            <Save :size="16" />
            {{ loading ? '正在保存…' : '保存配置' }}
          </button>
        </div>
      </form>

      <p v-if="settingsMessage" class="success-banner">
        <Check :size="16" />
        {{ settingsMessage }}
      </p>

      <p v-if="settingsError" class="error-banner">
        {{ settingsError }}
      </p>
    </section>

    <aside class="settings-help panel">
      <h3>最小权限建议</h3>
      <ol>
        <li>新建专用服务账号。</li>
        <li>将其赋予目标顶级群组 Reporter 或更高读取权限。</li>
        <li>创建仅含 <code>read_api</code> 的 Access Token。</li>
        <li>在本页填入群组数字 ID，不要填路径。</li>
      </ol>
      <p>
        首次执行“全量同步”后，系统会基于上次成功时间定时增量更新。
      </p>
    </aside>
  </div>

  <!-- 贡献者与邮箱别名 -->
  <section class="panel alias-panel">
    <div class="panel-head">
      <div>
        <h2>贡献者与邮箱别名</h2>
        <p>
          同一人使用多个 commit email 时，将邮箱别名添加到主贡献者，
          历史数据会立即重新归并。
        </p>
      </div>
      <UsersRound :size="19" />
    </div>

    <p v-if="aliasMessage" class="success-banner">
      <Check :size="16" />
      {{ aliasMessage }}
    </p>
    <p v-if="aliasError" class="error-banner">
      {{ aliasError }}
    </p>

    <div class="table-scroll">
      <table>
        <thead>
          <tr>
            <th>贡献者</th>
            <th>主邮箱</th>
            <th>已映射邮箱别名</th>
            <th>新增别名</th>
          </tr>
        </thead>

        <tbody>
          <tr v-for="user in users" :key="user.id">
            <td>
              <div class="person">
                <div class="avatar">
                  {{ user.name?.slice(0, 1) }}
                </div>
                <div>
                  <b>{{ user.name }}</b>
                  <small>
                    {{ user.username || '—' }}
                    <span v-if="user.isBot" class="tag">机器人</span>
                  </small>
                </div>
              </div>
            </td>

            <td>{{ user.email }}</td>

            <td>
              <div class="alias-list">
                <span
                  v-for="alias in aliases[user.id] || []"
                  :key="alias.id"
                  class="alias-chip"
                >
                  {{ alias.email }}
                  <button
                    title="删除别名"
                    type="button"
                    @click="removeAlias(alias)"
                  >
                    <Trash2 :size="12" />
                  </button>
                </span>

                <span
                  v-if="!(aliases[user.id] || []).length"
                  class="muted"
                >
                  无
                </span>
              </div>
            </td>

            <td>
              <div class="add-alias">
                <input
                  v-model="aliasInput[user.id]"
                  type="email"
                  placeholder="name@company.com"
                  @keyup.enter="addAlias(user)"
                />
                <button
                  class="button ghost small"
                  :disabled="aliasesLoading"
                  type="button"
                  @click="addAlias(user)"
                >
                  <Plus :size="15" />
                  添加
                </button>
              </div>
            </td>
          </tr>

          <tr v-if="!users.length">
            <td colspan="4" class="empty-state">
              {{ aliasesLoading ? '正在加载贡献者…' : '同步 GitLab 提交后，贡献者将自动出现在这里。' }}
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </section>

  <!-- 部门归属管理 -->
  <section class="panel alias-panel department-panel">
    <div class="panel-head">
      <div>
        <h2>部门归属管理</h2>
        <p>
          将任意层级的群组标记为部门，其自身及全部下级群组、项目自动归属该部门。
        </p>
      </div>
      <Building2 :size="20" />
    </div>

    <!-- 部门管理专属反馈区域 -->
    <div v-if="departmentMessage" class="department-feedback success">
      <CheckCircle2 :size="17" />
      <span>{{ departmentMessage }}</span>
      <button type="button" @click="departmentMessage = ''">
        <X :size="15" />
      </button>
    </div>

    <div v-if="departmentError" class="department-feedback error">
      <CircleAlert :size="17" />
      <span>{{ departmentError }}</span>
      <button type="button" @click="departmentError = ''">
        <X :size="15" />
      </button>
    </div>

    <!-- 统计概览 -->
    <div class="department-stats">
      <div class="department-stat">
        <div class="stat-icon department-stat-icon">
          <Building2 :size="19" />
        </div>
        <div>
          <span>已标记部门</span>
          <strong>{{ departmentStats.departments }}</strong>
        </div>
      </div>

      <div class="department-stat">
        <div class="stat-icon group-stat-icon">
          <FolderTree :size="19" />
        </div>
        <div>
          <span>群组总数</span>
          <strong>{{ departmentStats.total }}</strong>
        </div>
      </div>

      <div class="department-stat">
        <div class="stat-icon inherited-stat-icon">
          <ShieldCheck :size="19" />
        </div>
        <div>
          <span>继承部门的下级群组</span>
          <strong>{{ departmentStats.inherited }}</strong>
        </div>
      </div>

      <div class="department-stat">
        <div class="stat-icon available-stat-icon">
          <CheckCircle2 :size="19" />
        </div>
        <div>
          <span>可设置群组</span>
          <strong>{{ departmentStats.selectable }}</strong>
        </div>
      </div>
    </div>

    <!-- 添加部门 -->
    <div class="department-create">
      <div class="department-section-title">
        <div>
          <h3>添加部门归属</h3>
          <p>搜索并选择一个尚未被其他部门覆盖的群组。</p>
        </div>
        <span class="department-count">
          {{ availableDepartmentGroups.length }} 个可选
        </span>
      </div>

      <div class="department-picker-row">
        <div class="department-picker">
          <div
            class="department-picker-input"
            :class="{ focused: groupPickerOpen }"
          >
            <Search :size="17" />
            <input
              v-model="groupSearch"
              type="text"
              placeholder="搜索群组名称、完整路径或 GitLab ID"
              :disabled="departmentLoading || departmentSaving"
              @focus="groupPickerOpen = true"
              @keydown.esc="groupPickerOpen = false"
            />

            <button
              v-if="groupSearch || selectedDepartmentGroupId"
              type="button"
              title="清除选择"
              @click="clearSelectedGroup(); groupPickerOpen = true"
            >
              <X :size="15" />
            </button>

            <button
              type="button"
              title="展开群组列表"
              @click="groupPickerOpen = !groupPickerOpen"
            >
              <ChevronDown :size="17" />
            </button>
          </div>

          <div v-if="groupPickerOpen" class="department-picker-menu">
            <div class="picker-menu-head">
              <span>群组列表</span>
              <span>{{ filteredGroups.length }} 个结果</span>
            </div>

            <div v-if="departmentLoading" class="picker-empty">
              正在加载群组…
            </div>

            <div
              v-else-if="!filteredGroups.length"
              class="picker-empty"
            >
              没有找到匹配的群组。
            </div>

            <div v-else class="picker-options">
              <button
                v-for="group in filteredGroups"
                :key="group.id"
                type="button"
                class="picker-option"
                :class="[
                  `status-${getGroupStatus(group).type}`,
                  {
                    selected: String(group.id) === String(selectedDepartmentGroupId),
                    disabled: getGroupStatus(group).type !== 'available',
                  },
                ]"
                :disabled="getGroupStatus(group).type !== 'available'"
                @click="chooseGroup(group)"
              >
                <span class="picker-option-icon">
                  <Check
                    v-if="
                      getGroupStatus(group).type === 'marked' ||
                      getGroupStatus(group).type === 'inherited'
                    "
                    :size="16"
                  />
                  <ShieldCheck
                    v-else-if="getGroupStatus(group).type === 'blocked'"
                    :size="16"
                  />
                  <FolderTree v-else :size="16" />
                </span>

                <span class="picker-option-main">
                  <strong>{{ group.fullPath || group.name }}</strong>
                  <small>
                    {{ group.name }}
                    <template v-if="group.gitlabId">
                      · ID {{ group.gitlabId }}
                    </template>
                  </small>
                </span>

                <span
                  class="picker-status"
                  :class="`picker-status-${getGroupStatus(group).type}`"
                >
                  {{ getGroupStatus(group).label }}
                </span>

                <Check
                  v-if="String(group.id) === String(selectedDepartmentGroupId)"
                  class="picker-selected-check"
                  :size="17"
                />
              </button>
            </div>

            <div class="picker-menu-foot">
              <span>
                <CheckCircle2 :size="13" />
                可设置
              </span>
              <span>
                <Check :size="13" />
                已标记或继承部门
              </span>
              <span>
                <ShieldCheck :size="13" />
                下级已有部门
              </span>
            </div>
          </div>
        </div>

        <button
          class="button primary department-submit"
          type="button"
          :disabled="
            !selectedGroup ||
            departmentSaving ||
            departmentLoading
          "
          @click="updateDepartment"
        >
          <Plus :size="16" />
          {{ departmentSaving ? '正在保存…' : '设为部门' }}
        </button>

        <button
          class="button secondary department-refresh"
          type="button"
          :disabled="departmentLoading || departmentSaving"
          @click="loadGroups"
        >
          <RefreshCw
            :size="15"
            :class="{ spinning: departmentLoading }"
          />
          刷新
        </button>
      </div>

      <div v-if="selectedGroup" class="selected-group-preview">
        <CheckCircle2 :size="16" />
        <div>
          <strong>已选择：{{ selectedGroup.fullPath || selectedGroup.name }}</strong>
          <span>标记后，该群组及其全部下级群组和项目将归属此部门。</span>
        </div>
      </div>

      <div class="department-rules">
        <div class="rules-icon">
          <ShieldCheck :size="18" />
        </div>
        <div>
          <strong>部门归属规则</strong>
          <ul>
            <li>可以选择任意层级的群组，不限于顶级群组。</li>
            <li>标记后，该群组及其全部下级群组和项目自动归属此部门。</li>
            <li>已标记群组及其下级群组会显示勾选状态，不能重复选择。</li>
            <li>如果某个群组的下级已经标记为部门，该群组也不能再标记。</li>
            <li>取消标记只取消当前群组的部门属性，不会删除或修改群组。</li>
          </ul>
        </div>
      </div>
    </div>

    <!-- 已标记部门 -->
    <div class="department-list">
      <div class="department-section-title department-list-title">
        <div>
          <h3>已标记的部门</h3>
          <p>当前作为部门归属节点的群组。</p>
        </div>
        <span class="department-count">
          {{ departmentGroups.length }} 个部门
        </span>
      </div>

      <div v-if="departmentLoading && !groups.length" class="department-empty">
        <RefreshCw :size="20" class="spinning" />
        正在加载群组数据…
      </div>

      <div
        v-else-if="!departmentGroups.length"
        class="department-empty"
      >
        <Building2 :size="25" />
        <strong>暂未设置部门</strong>
        <span>从上方选择一个群组，即可将它设置为部门。</span>
      </div>

      <div v-else class="department-card-grid">
        <article
          v-for="group in departmentGroups"
          :key="group.id"
          class="department-card"
        >
          <div class="department-card-head">
            <div class="department-card-icon">
              <Building2 :size="19" />
            </div>
            <span class="department-card-badge">
              <CheckCircle2 :size="13" />
              已标记
            </span>
          </div>

          <div class="department-card-content">
            <h4>{{ group.name || group.fullPath }}</h4>
            <p class="department-card-path">
              <FolderTree :size="14" />
              {{ group.fullPath || '—' }}
            </p>
            <p class="department-card-desc">
              {{ group.description || '暂无描述' }}
            </p>
          </div>

          <div class="department-card-meta">
            <span>GitLab ID</span>
            <strong>{{ group.gitlabId || '—' }}</strong>
          </div>

          <div class="department-card-desc">
            <ShieldCheck :size="14" />
            该群组及其全部下级群组、项目归属此部门
          </div>

          <div class="department-card-actions">
            <a
              v-if="group.webUrl"
              :href="group.webUrl"
              target="_blank"
              rel="noopener noreferrer"
            >
              查看 GitLab
              <ChevronRight :size="14" />
            </a>

            <button
              type="button"
              class="button ghost small danger"
              :disabled="departmentSaving"
              @click="removeDepartment(group)"
            >
              <Trash2 :size="14" />
              取消标记
            </button>
          </div>
        </article>
      </div>
    </div>
  </section>
  <!-- 部门取消标记弹窗 -->
  <Teleport to="body">
    <Transition name="dialog">
      <div
        v-if="departmentDialog && pendingRemoveGroup"
        class="department-modal-mask"
        @click.self="closeDepartmentDialog"
        @keydown.esc="closeDepartmentDialog"
      >
        <div
          class="department-modal"
          role="dialog"
          aria-modal="true"
          aria-labelledby="department-modal-title"
        >
          <div class="department-modal-head">
            <div class="department-modal-icon">
              <Trash2 :size="21" />
            </div>

            <button
              class="department-modal-close"
              type="button"
              :disabled="departmentSaving"
              @click="closeDepartmentDialog"
            >
              <X :size="18" />
            </button>
          </div>

          <div class="department-modal-content">
            <h3 id="department-modal-title">取消部门标记</h3>

            <p class="department-modal-description">
              确定要取消以下群组的部门标记吗？
            </p>

            <div class="department-modal-group">
              <div class="department-modal-group-icon">
                <Building2 :size="19" />
              </div>

              <div>
                <strong>
                  {{ pendingRemoveGroup.name || pendingRemoveGroup.fullPath }}
                </strong>
                <span>{{ pendingRemoveGroup.fullPath || '—' }}</span>
              </div>
            </div>

            <div class="department-modal-warning">
              <CircleAlert :size="17" />
              <div>
                <strong>取消后的影响</strong>
                <p>
                  该群组不再作为部门归属节点，其下级群组和项目也不再通过此标记继承部门归属。
                  群组及项目本身不会被删除。
                </p>
              </div>
            </div>
          </div>

          <div class="department-modal-actions">
            <button
              class="button secondary"
              type="button"
              :disabled="departmentSaving"
              @click="closeDepartmentDialog"
            >
              保留部门标记
            </button>

            <button
              class="button danger-confirm"
              type="button"
              :disabled="departmentSaving"
              @click="confirmRemoveDepartment"
            >
              <Trash2 :size="15" />
              {{ departmentSaving ? '正在处理…' : '确认取消标记' }}
            </button>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<style scoped>
/* 部门管理整体 */
.department-panel {
  margin-top: 20px;
}

.department-panel .panel-head {
  margin-bottom: 20px;
}

.department-panel .panel-head p {
  max-width: 720px;
  line-height: 1.7;
}

.department-list-title {
  padding: 0 8px;
  margin-bottom: 18px;
}

.department-list-title > div {
  min-width: 0;
}

.department-list-title h3 {
  line-height: 1.5;
}

.department-list-title p {
  margin-top: 6px;
}

.department-list-title .department-count {
  margin-left: 16px;
  padding: 6px 12px;
  white-space: nowrap;
}

/* 独立反馈提示 */
.department-feedback {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 12px 14px;
  margin-bottom: 16px;
  border-radius: 9px;
  font-size: 13px;
  line-height: 1.6;
}

.department-feedback span {
  flex: 1;
  min-width: 0;
  overflow-wrap: anywhere;
}

.department-feedback button {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 2px;
  border: 0;
  background: transparent;
  color: inherit;
  cursor: pointer;
  opacity: .7;
}

.department-feedback.success {
  color: #16834a;
  background: #edf9f1;
  border: 1px solid #ccebd7;
}

.department-feedback.error {
  color: #c0392b;
  background: #fff2f0;
  border: 1px solid #f4d0ca;
}

/* 统计卡片 */
.department-stats {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
  margin-bottom: 26px;
}

.department-stat {
  display: flex;
  align-items: center;
  gap: 12px;
  min-width: 0;
  padding: 16px;
  border: 1px solid var(--border-color, #e8ebf0);
  border-radius: 11px;
  background: var(--panel-bg, #fff);
}

.stat-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  flex: 0 0 40px;
  width: 40px;
  height: 40px;
  border-radius: 10px;
}

.department-stat-icon {
  color: #3568bd;
  background: #edf3ff;
}

.group-stat-icon {
  color: #68758a;
  background: #f0f2f5;
}

.inherited-stat-icon {
  color: #16834a;
  background: #eaf7ef;
}

.available-stat-icon {
  color: #9a6a16;
  background: #fff6e5;
}

.department-stat > div:last-child {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}

.department-stat span {
  color: var(--text-secondary, #737b89);
  font-size: 12px;
  white-space: nowrap;
}

.department-stat strong {
  color: var(--text-primary, #252b36);
  font-size: 23px;
  line-height: 1.2;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}

/* 部门创建区域 */
.department-create {
  padding: 20px;
  border: 1px solid var(--border-color, #e8ebf0);
  border-radius: 12px;
  background: var(--surface-secondary, #fafbfc);
}

.department-section-title {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  margin-bottom: 16px;
}

.department-section-title h3 {
  margin: 0;
  color: var(--text-primary, #252b36);
  font-size: 15px;
  font-weight: 650;
}

.department-section-title p {
  margin: 5px 0 0;
  color: var(--text-secondary, #7b8492);
  font-size: 12px;
  line-height: 1.6;
}

.department-count {
  flex: 0 0 auto;
  padding: 5px 10px;
  color: var(--text-secondary, #687385);
  background: var(--panel-bg, #fff);
  border: 1px solid var(--border-color, #e8ebf0);
  border-radius: 20px;
  font-size: 12px;
}

/* 群组选择器 */
.department-picker-row {
  display: flex;
  align-items: flex-start;
  gap: 10px;
}

.department-picker {
  position: relative;
  flex: 1;
  min-width: 200px;
}

.department-picker-input {
  display: flex;
  align-items: center;
  gap: 9px;
  min-height: 43px;
  padding: 0 11px;
  border: 1px solid var(--border-color, #dce1e8);
  border-radius: 8px;
  background: var(--panel-bg, #fff);
  color: var(--text-secondary, #7b8492);
  transition: border-color .15s, box-shadow .15s;
}

.department-picker-input.focused {
  border-color: var(--primary-color, #4779d1);
  box-shadow: 0 0 0 3px rgba(71, 121, 209, .1);
}

.department-picker-input input {
  flex: 1;
  width: 0;
  min-width: 0;
  height: 40px;
  padding: 0;
  border: 0;
  outline: none;
  background: transparent;
  color: var(--text-primary, #252b36);
  font-size: 13px;
}

.department-picker-input input::placeholder {
  color: var(--text-secondary, #9aa1ad);
}

.department-picker-input button {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 4px;
  border: 0;
  border-radius: 5px;
  background: transparent;
  color: var(--text-secondary, #7b8492);
  cursor: pointer;
}

.department-picker-input button:hover {
  background: var(--surface-secondary, #f1f3f6);
}

.department-picker-menu {
  position: absolute;
  z-index: 20;
  top: calc(100% + 7px);
  left: 0;
  right: 0;
  overflow: hidden;
  border: 1px solid var(--border-color, #e1e5eb);
  border-radius: 10px;
  background: var(--panel-bg, #fff);
  box-shadow: 0 12px 32px rgba(25, 35, 55, .14);
}

.picker-menu-head,
.picker-menu-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 10px 13px;
  color: var(--text-secondary, #7b8492);
  background: var(--surface-secondary, #f8f9fb);
  font-size: 11px;
}

.picker-menu-head {
  border-bottom: 1px solid var(--border-color, #e8ebf0);
}

.picker-menu-foot {
  justify-content: flex-start;
  flex-wrap: wrap;
  border-top: 1px solid var(--border-color, #e8ebf0);
}

.picker-menu-foot span {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.picker-options {
  max-height: 300px;
  overflow-y: auto;
  padding: 5px;
}

.picker-option {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  padding: 10px;
  border: 0;
  border-radius: 7px;
  background: transparent;
  text-align: left;
  cursor: pointer;
  transition: background .12s;
}

.picker-option:not(:disabled):hover {
  background: var(--surface-secondary, #f3f6fa);
}

.picker-option.selected {
  background: #edf4ff;
}

.picker-option.disabled {
  cursor: not-allowed;
  opacity: .78;
}

.picker-option-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  flex: 0 0 29px;
  width: 29px;
  height: 29px;
  border-radius: 7px;
  color: #68758a;
  background: #f0f2f5;
}

.status-marked .picker-option-icon {
  color: #16834a;
  background: #e6f6ec;
}

.status-inherited .picker-option-icon {
  color: #16834a;
  background: #e6f6ec;
}

.status-blocked .picker-option-icon {
  color: #a56b16;
  background: #fff4df;
}

.picker-option-main {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}

.picker-option-main strong {
  overflow: hidden;
  color: var(--text-primary, #303744);
  font-size: 12px;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.picker-option-main small {
  overflow: hidden;
  color: var(--text-secondary, #89919e);
  font-size: 11px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.picker-status {
  flex: 0 0 auto;
  padding: 4px 7px;
  border-radius: 5px;
  font-size: 10px;
}

.picker-status-available {
  color: #3568bd;
  background: #edf3ff;
}

.picker-status-marked,
.picker-status-inherited {
  color: #16834a;
  background: #eaf7ef;
}

.picker-status-blocked {
  color: #986515;
  background: #fff4df;
}

.picker-selected-check {
  flex: 0 0 auto;
  color: #3568bd;
}

.picker-empty {
  padding: 25px 12px;
  color: var(--text-secondary, #89919e);
  text-align: center;
  font-size: 12px;
}

.department-submit,
.department-refresh {
  min-height: 43px;
  flex: 0 0 auto;
}

.department-submit {
  white-space: nowrap;
}

.department-refresh {
  white-space: nowrap;
}

/* 已选择群组预览 */
.selected-group-preview {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  margin-top: 12px;
  padding: 11px 13px;
  border: 1px solid #cfe6d7;
  border-radius: 8px;
  color: #16834a;
  background: #f0faf3;
}

.selected-group-preview > svg {
  flex: 0 0 auto;
  margin-top: 1px;
}

.selected-group-preview div {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}

.selected-group-preview strong {
  overflow-wrap: anywhere;
  font-size: 12px;
}

.selected-group-preview span {
  color: #54836a;
  font-size: 11px;
  line-height: 1.5;
}

/* 规则说明 */
.department-rules {
  display: flex;
  align-items: flex-start;
  gap: 11px;
  margin-top: 16px;
  padding: 14px;
  border: 1px solid var(--border-color, #e8ebf0);
  border-radius: 9px;
  background: var(--panel-bg, #fff);
}

.rules-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  flex: 0 0 32px;
  width: 32px;
  height: 32px;
  border-radius: 8px;
  color: #4779c9;
  background: #edf3ff;
}

.department-rules strong {
  color: var(--text-primary, #303744);
  font-size: 12px;
}

.department-rules ul {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 6px 22px;
  margin: 9px 0 0;
  padding-left: 17px;
  color: var(--text-secondary, #77808e);
  font-size: 11px;
  line-height: 1.65;
}

/* 已标记部门卡片 */
.department-list {
  margin-top: 27px;
}

.department-card-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 13px;
}

.department-card {
  min-width: 0;
  padding: 16px;
  border: 1px solid var(--border-color, #e5e9ef);
  border-radius: 11px;
  background: var(--panel-bg, #fff);
  transition: border-color .15s, box-shadow .15s;
}

.department-card:hover {
  border-color: #cbd8eb;
  box-shadow: 0 4px 14px rgba(35, 55, 85, .05);
}

.department-card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.department-card-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  border-radius: 9px;
  color: #3568bd;
  background: #edf3ff;
}

.department-card-badge {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 4px 8px;
  border-radius: 20px;
  color: #16834a;
  background: #eaf7ef;
  font-size: 11px;
}

.department-card-content {
  margin-top: 13px;
}

.department-card-content h4 {
  overflow: hidden;
  margin: 0;
  color: var(--text-primary, #303744);
  font-size: 15px;
  font-weight: 650;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.department-card-path {
  display: flex;
  align-items: flex-start;
  gap: 6px;
  margin: 8px 0 0;
  color: var(--text-secondary, #7b8492);
  font-size: 11px;
  line-height: 1.6;
  overflow-wrap: anywhere;
}

.department-card-path svg {
  flex: 0 0 auto;
  margin-top: 1px;
}

.department-card-meta {
  display: flex;
  justify-content: space-between;
  gap: 10px;
  margin-top: 14px;
  padding: 10px 0;
  border-top: 1px solid var(--border-color, #edf0f4);
  border-bottom: 1px solid var(--border-color, #edf0f4);
  color: var(--text-secondary, #7b8492);
  font-size: 11px;
}

.department-card-meta strong {
  color: var(--text-primary, #303744);
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}

.department-card-desc {
  display: flex;
  align-items: flex-start;
  gap: 6px;
  margin-top: 11px;
  color: #54836a;
  font-size: 11px;
  line-height: 1.5;
}

.department-card-desc svg {
  flex: 0 0 auto;
}

.department-card-actions {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-top: 14px;
}

.department-card-actions a {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  color: var(--primary-color, #4779d1);
  font-size: 11px;
  text-decoration: none;
}

.department-card-actions a:hover {
  text-decoration: underline;
}

.department-card-actions .button {
  margin-left: auto;
}

.department-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 9px;
  min-height: 150px;
  padding: 25px;
  border: 1px dashed var(--border-color, #dfe4eb);
  border-radius: 10px;
  color: var(--text-secondary, #8a93a1);
  text-align: center;
  font-size: 12px;
}

.department-empty strong {
  color: var(--text-primary, #4a5260);
  font-size: 13px;
}

.department-empty span {
  font-size: 11px;
}

.spinning {
  animation: spin 1s linear infinite;
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

/* 响应式 */
@media (max-width: 900px) {
  .department-stats {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .department-card-grid {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 640px) {
  .department-create {
    padding: 14px;
  }

  .department-picker-row {
    flex-wrap: wrap;
  }

  .department-picker {
    flex-basis: 100%;
  }

  .department-submit,
  .department-refresh {
    flex: 1;
    justify-content: center;
  }

  .department-rules ul {
    grid-template-columns: 1fr;
  }

  .department-stats {
    gap: 8px;
  }

  .department-stat {
    padding: 11px;
    gap: 9px;
  }

  .stat-icon {
    flex-basis: 34px;
    width: 34px;
    height: 34px;
  }

  .department-stat strong {
    font-size: 20px;
  }

  .department-stat span {
    font-size: 11px;
  }

  .department-section-title {
    align-items: flex-start;
  }
}
/* 已标记部门标题留白 */
.department-list-title {
  padding: 0 8px;
  margin-bottom: 18px;
}

.department-list-title > div {
  min-width: 0;
}

.department-list-title h3 {
  line-height: 1.5;
}

.department-list-title p {
  margin-top: 6px;
}

.department-list-title .department-count {
  margin-left: 16px;
  padding: 6px 12px;
  white-space: nowrap;
}

/* 自定义确认弹窗 */
.department-modal-mask {
  position: fixed;
  inset: 0;
  z-index: 9999;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
  background: rgba(15, 23, 42, .48);
  backdrop-filter: blur(3px);
}

.department-modal {
  width: 100%;
  max-width: 460px;
  overflow: hidden;
  border: 1px solid rgba(255, 255, 255, .65);
  border-radius: 15px;
  background: var(--panel-bg, #fff);
  box-shadow: 0 24px 70px rgba(15, 23, 42, .24);
}

.department-modal-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 22px 24px 0;
}

.department-modal-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 44px;
  height: 44px;
  border-radius: 12px;
  color: #c34b42;
  background: #fff0ee;
}

.department-modal-close {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  padding: 0;
  border: 0;
  border-radius: 8px;
  color: var(--text-secondary, #7b8492);
  background: transparent;
  cursor: pointer;
}

.department-modal-close:hover {
  background: var(--surface-secondary, #f2f4f7);
}

.department-modal-content {
  padding: 18px 24px 22px;
}

.department-modal-content h3 {
  margin: 0;
  color: var(--text-primary, #252b36);
  font-size: 19px;
  font-weight: 700;
}

.department-modal-description {
  margin: 9px 0 17px;
  color: var(--text-secondary, #7b8492);
  font-size: 13px;
  line-height: 1.7;
}

.department-modal-group {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 13px;
  border: 1px solid var(--border-color, #e7eaf0);
  border-radius: 10px;
  background: var(--surface-secondary, #f8f9fb);
}

.department-modal-group-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  flex: 0 0 38px;
  width: 38px;
  height: 38px;
  border-radius: 9px;
  color: #3568bd;
  background: #eaf1ff;
}

.department-modal-group > div:last-child {
  display: flex;
  flex-direction: column;
  gap: 5px;
  min-width: 0;
}

.department-modal-group strong {
  color: var(--text-primary, #303744);
  font-size: 13px;
}

.department-modal-group span {
  color: var(--text-secondary, #7b8492);
  font-size: 11px;
  overflow-wrap: anywhere;
}

.department-modal-warning {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  margin-top: 14px;
  padding: 12px;
  border: 1px solid #f2dfb9;
  border-radius: 9px;
  color: #9a6a16;
  background: #fff9ed;
}

.department-modal-warning > svg {
  flex: 0 0 auto;
  margin-top: 1px;
}

.department-modal-warning strong {
  font-size: 12px;
}

.department-modal-warning p {
  margin: 5px 0 0;
  color: #8b744d;
  font-size: 11px;
  line-height: 1.7;
}

.department-modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  padding: 15px 24px 20px;
  border-top: 1px solid var(--border-color, #edf0f4);
}

.danger-confirm {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 7px;
  min-height: 36px;
  padding: 0 14px;
  border: 1px solid #c7463c;
  border-radius: 7px;
  color: #fff;
  background: #c7463c;
  font-size: 12px;
  cursor: pointer;
}

.danger-confirm:hover:not(:disabled) {
  border-color: #ad362e;
  background: #ad362e;
}

.danger-confirm:disabled {
  opacity: .6;
  cursor: not-allowed;
}

.department-modal-close:disabled {
  opacity: .5;
  cursor: not-allowed;
}

/* 弹窗动画 */
.dialog-enter-active,
.dialog-leave-active {
  transition: opacity .18s ease;
}

.dialog-enter-active .department-modal,
.dialog-leave-active .department-modal {
  transition: transform .18s ease, opacity .18s ease;
}

.dialog-enter-from,
.dialog-leave-to {
  opacity: 0;
}

.dialog-enter-from .department-modal,
.dialog-leave-to .department-modal {
  opacity: 0;
  transform: translateY(10px) scale(.98);
}

@media (max-width: 520px) {
  .department-modal-actions {
    flex-direction: column-reverse;
  }

  .department-modal-actions button {
    width: 100%;
    justify-content: center;
  }
}
</style>
