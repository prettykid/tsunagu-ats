<script setup lang="ts">
defineProps<{ title: string; back?: { to: string; label: string } }>()
</script>

<template>
  <UDashboardPanel>
    <template #header>
      <UDashboardNavbar>
        <template #leading><UDashboardSidebarCollapse /></template>
        <template #title>
          <nav v-if="back" class="breadcrumb flex items-center gap-1.5 text-sm font-normal" aria-label="パンくず">
            <RouterLink :to="back.to" class="text-muted hover:text-primary">{{ back.label }}</RouterLink>
            <UIcon name="i-lucide-chevron-right" class="size-4 text-dimmed" />
          </nav>
          <h1 class="truncate text-base font-bold">{{ title }}</h1>
          <slot name="badge" />
        </template>
        <template #right><slot name="actions" /></template>
      </UDashboardNavbar>
    </template>
    <template #body>
      <main class="mx-auto flex w-full max-w-6xl flex-col gap-6"><slot /></main>
    </template>
  </UDashboardPanel>
</template>
