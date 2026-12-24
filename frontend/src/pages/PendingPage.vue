<script setup lang="ts">
defineProps<{ title: string; notFound?: boolean }>()
</script>

<template>
  <h1>{{ title }}</h1>
  <p v-if="notFound"><RouterLink to="/">トップへ戻る</RouterLink></p>
  <p v-else class="card muted">この画面は準備中です。</p>
</template>
