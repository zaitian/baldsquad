<script setup lang="ts">
const { pick } = useLocale()

const props = withDefaults(defineProps<{
  type?: 'loading' | 'empty' | 'error'
  icon?: string
  title?: string
  description?: string
  compact?: boolean
}>(), {
  type: 'empty',
  icon: '',
  title: '',
  description: '',
  compact: false
})

const defaultIcons: Record<string, string> = { loading: '', empty: '📭', error: '⚠️' }
const resolvedIcon = computed(() => props.icon || defaultIcons[props.type] || '')
</script>

<template>
  <div class="state-block" :class="[`state-${type}`, { compact }]" role="status" aria-live="polite">
    <template v-if="type === 'loading'">
      <span class="state-spinner" aria-hidden="true"></span>
      <div class="state-text">{{ title || pick('加载中…', 'Loading…') }}</div>
    </template>
    <template v-else>
      <div class="state-icon" aria-hidden="true">{{ resolvedIcon }}</div>
      <div v-if="title" class="state-title">{{ title }}</div>
      <div v-if="description" class="state-desc">{{ description }}</div>
    </template>
    <div v-if="$slots.default" class="state-body"><slot /></div>
    <div v-if="$slots.action" class="state-action"><slot name="action" /></div>
  </div>
</template>
