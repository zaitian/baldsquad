<script setup lang="ts">
import { ElMessage } from 'element-plus'

definePageMeta({
  layout: 'admin',
  middleware: 'admin'
})

const { api } = useApi()
const { loadSiteConfig } = useSiteConfig()

const { data, pending, refresh } = await useAsyncData('admin-site-config', () => api<any>('/admin/site/config'))

const form = reactive({
  site_name: 'BaldSquad',
  description: '',
  footer_text: '',
  announcement: '',
  theme_preset: 'blue'
})
const saving = ref(false)

function applyConfig(config: Record<string, any> | undefined) {
  if (!config) return
  Object.assign(form, {
    site_name: config.site_name || 'BaldSquad',
    description: config.description || '',
    footer_text: config.footer_text || '',
    announcement: config.announcement || '',
    theme_preset: config.theme_preset || 'blue'
  })
}
applyConfig(data.value?.config)
watch(data, (value) => applyConfig(value?.config))

const themes = [
  { value: 'blue', label: '经典蓝', color: '#2563eb', desc: '默认主题，沉稳清晰' },
  { value: 'emerald', label: '森林绿', color: '#059669', desc: '清爽护眼' },
  { value: 'violet', label: '丁香紫', color: '#7c3aed', desc: '现代活力' },
  { value: 'amber', label: '活力橙', color: '#d97706', desc: '温暖醒目' }
]

async function save() {
  if (!form.site_name.trim()) {
    ElMessage.warning('请填写站点名称')
    return
  }
  saving.value = true
  try {
    await api('/admin/site/config', { method: 'PUT', body: { ...form } })
    ElMessage.success('站点配置已保存')
    await Promise.all([refresh(), loadSiteConfig(true)])
  } catch (err) {
    ElMessage.error(getErrorMessage(err, '保存失败'))
  } finally {
    saving.value = false
  }
}

useHead({ title: '站点设置 - BaldSquad 后台' })
</script>

<template>
  <div>
    <div class="admin-toolbar">
      <div>
        <h2 style="margin: 0; font-size: 19px">站点设置</h2>
        <p class="muted small" style="margin: 2px 0 0">配置站点名称、简介、公告、页脚与界面主题（多站点可分别部署并设置不同配置）</p>
      </div>
      <div style="display: flex; gap: 10px">
        <button class="btn btn-outline" @click="refresh()">重置</button>
        <button class="btn btn-primary" :disabled="saving" @click="save">{{ saving ? '保存中…' : '保存配置' }}</button>
      </div>
    </div>

    <div v-if="pending" class="admin-card">加载中…</div>
    <template v-else>
      <div class="admin-card" style="margin-bottom: 20px">
        <el-form label-width="110px" style="max-width: 680px">
          <el-form-item label="站点名称" required>
            <el-input v-model="form.site_name" maxlength="40" show-word-limit placeholder="例如：BaldSquad" />
          </el-form-item>
          <el-form-item label="站点简介">
            <el-input v-model="form.description" type="textarea" :rows="2" maxlength="200" show-word-limit placeholder="用于首页与搜索引擎描述" />
          </el-form-item>
          <el-form-item label="顶部公告">
            <el-input v-model="form.announcement" maxlength="200" show-word-limit placeholder="留空则不显示公告栏" />
          </el-form-item>
          <el-form-item label="页脚文案">
            <el-input v-model="form.footer_text" maxlength="200" show-word-limit placeholder="显示在前台页脚" />
          </el-form-item>
        </el-form>
      </div>

      <div class="admin-card">
        <h3 style="margin: 0 0 4px; font-size: 15px">🎨 主题预设</h3>
        <p class="muted small" style="margin: 0 0 16px">选择站点主色调，保存后前台立即生效</p>
        <div class="theme-grid">
          <button
            v-for="theme in themes"
            :key="theme.value"
            type="button"
            class="theme-card"
            :class="{ active: form.theme_preset === theme.value }"
            @click="form.theme_preset = theme.value"
          >
            <span class="theme-swatch" :style="{ background: theme.color }"></span>
            <span class="theme-info">
              <strong>{{ theme.label }}</strong>
              <span class="muted small">{{ theme.desc }}</span>
            </span>
          </button>
        </div>
      </div>
    </template>
  </div>
</template>
