<script setup lang="ts">
const { pick } = useLocale()

const props = withDefaults(
  defineProps<{
    user?: { username?: string; avatar?: string } | null
    size?: 'sm' | 'md' | 'lg'
  }>(),
  { size: 'md' }
)

const avatar = computed(() => (props.user?.avatar || '').trim())
const isImage = computed(
  () => avatar.value.startsWith('/') || avatar.value.startsWith('http://') || avatar.value.startsWith('https://')
)
const label = computed(() => avatar.value || (props.user?.username || '?').slice(0, 1).toUpperCase())
</script>

<template>
  <img
    v-if="isImage"
    :src="avatar"
    class="user-avatar avatar-img"
    :class="`avatar-${size}`"
    :alt="pick(`${user?.username || '用户'}的头像`, `${user?.username || 'User'}'s avatar`)"
  />
  <span v-else class="user-avatar" :class="`avatar-${size}`">{{ label }}</span>
</template>
