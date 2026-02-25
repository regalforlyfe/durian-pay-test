<template>
  <div :class="['animate-pulse rounded-md bg-gray-200', props.class]" />
</template>

<script setup lang="ts">
const props = defineProps<{ class?: string }>()
</script>
