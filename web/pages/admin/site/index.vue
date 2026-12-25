<script setup lang="ts">
import { ElMessage } from 'element-plus'

definePageMeta({
  layout: 'admin',
  middleware: 'admin'
})

const { api } = useApi()
const { pick } = useLocale()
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

const themes = computed(() => [
  { value: 'blue', label: pick('经典蓝', 'Classic Blue'), color: '#2563eb', desc: pick('默认主题，沉稳清晰', 'Default theme, calm and clear') },
  { value: 'emerald', label: pick('森林绿', 'Forest Green'), color: '#059669', desc: pick('清爽护眼', 'Fresh and easy on the eyes') },
  { value: 'violet', label: pick('丁香紫', 'Lilac Violet'), color: '#7c3aed', desc: pick('现代活力', 'Modern and vibrant') },
  { value: 'amber', label: pick('活力橙', 'Vibrant Amber'), color: '#d97706', desc: pick('温暖醒目', 'Warm and eye-catching') }
])

async function save() {
  if (!form.site_name.trim()) {
    ElMessage.warning(pick('请填写站点名称', 'Please fill in the site name'))
    return
  }
  saving.value = true
  try {
    await api('/admin/site/config', { method: 'PUT', body: { ...form } })
    ElMessage.success(pick('站点配置已保存', 'Site configuration saved'))
    await Promise.all([refresh(), loadSiteConfig(true)])
  } catch (err) {
    ElMessage.error(getErrorMessage(err, pick('保存失败', 'Failed to save')))
  } finally {
    saving.value = false
  }
}

useHead({ title: () => pick('站点设置 - BaldSquad 后台', 'Site Settings - BaldSquad Admin') })
</script>

<template>
  <div>
    <div class="admin-toolbar">
      <div>
        <h2 style="margin: 0; font-size: 19px">{{ pick('站点设置', 'Site Settings') }}</h2>
        <p class="muted small" style="margin: 2px 0 0">{{ pick('配置站点名称、简介、公告、页脚与界面主题（多站点可分别部署并设置不同配置）', 'Configure the site name, description, announcement, footer and interface theme (multiple sites can be deployed separately with different settings)') }}</p>
      </div>
      <div style="display: flex; gap: 10px">
        <button class="btn btn-outline" @click="refresh()">{{ pick('重置', 'Reset') }}</button>
        <button class="btn btn-primary" :disabled="saving" @click="save">{{ saving ? pick('保存中…', 'Saving…') : pick('保存配置', 'Save Configuration') }}</button>
      </div>
    </div>

    <div v-if="pending" class="admin-card">{{ pick('加载中…', 'Loading…') }}</div>
    <template v-else>
      <div class="admin-card" style="margin-bottom: 20px">
        <el-form label-width="110px" style="max-width: 680px">
          <el-form-item :label="pick('站点名称', 'Site Name')" required>
            <el-input v-model="form.site_name" maxlength="40" show-word-limit :placeholder="pick('例如：BaldSquad', 'e.g. BaldSquad')" />
          </el-form-item>
          <el-form-item :label="pick('站点简介', 'Site Description')">
            <el-input v-model="form.description" type="textarea" :rows="2" maxlength="200" show-word-limit :placeholder="pick('用于首页与搜索引擎描述', 'Used on the homepage and as the search engine description')" />
          </el-form-item>
          <el-form-item :label="pick('顶部公告', 'Top Announcement')">
            <el-input v-model="form.announcement" maxlength="200" show-word-limit :placeholder="pick('留空则不显示公告栏', 'Leave empty to hide the announcement bar')" />
          </el-form-item>
          <el-form-item :label="pick('页脚文案', 'Footer Text')">
            <el-input v-model="form.footer_text" maxlength="200" show-word-limit :placeholder="pick('显示在前台页脚', 'Shown in the public site footer')" />
          </el-form-item>
        </el-form>
      </div>

      <div class="admin-card">
        <h3 style="margin: 0 0 4px; font-size: 15px">{{ pick('🎨 主题预设', '🎨 Theme Presets') }}</h3>
        <p class="muted small" style="margin: 0 0 16px">{{ pick('选择站点主色调，保存后前台立即生效', 'Choose the site primary color; takes effect on the public site right after saving') }}</p>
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
