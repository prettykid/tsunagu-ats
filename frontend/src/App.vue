<script setup lang="ts">
import { ja } from '@nuxt/ui/locale'
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import ConfirmDialog from './components/ConfirmDialog.vue'
import MethodSwitch from './components/MethodSwitch.vue'

const route = useRoute()
const menu = [
  { to: '/jobs', label: '求人一覧', icon: 'i-lucide-briefcase' },
  { to: '/applicants', label: '応募者一覧', icon: 'i-lucide-users' },
  { to: '/talent-pool', label: 'タレントプール', icon: 'i-lucide-archive-restore' },
  { to: '/excluded', label: 'プール対象外', icon: 'i-lucide-user-x' },
]
/** 応募者の詳細では、遷移元のメニューを選択中にする。 */
const active = computed(() => {
  if (!route.path.startsWith('/candidates/')) return route.path
  return { job: '/jobs', pool: '/talent-pool', excluded: '/excluded' }[String(route.query.from)] ?? '/applicants'
})
const items = computed(() => menu.map((m) => ({ ...m, active: active.value.startsWith(m.to) })))
</script>

<template>
  <UApp :locale="ja" :toaster="{ position: 'top-center' }">
    <UDashboardGroup>
      <UDashboardSidebar collapsible :ui="{ footer: 'border-t border-default' }">
        <template #header="{ collapsed }">
          <RouterLink to="/" class="brand flex items-center gap-2.5 font-bold" aria-label="Tsunagu ATS">
            <span class="grid size-8 place-items-center rounded-lg bg-primary text-inverted">
              <UIcon name="i-lucide-link" class="size-4.5" />
            </span>
            <span v-if="!collapsed">Tsunagu ATS</span>
          </RouterLink>
        </template>
        <template #default="{ collapsed }">
          <UNavigationMenu :collapsed="collapsed" :items="items" orientation="vertical" aria-label="メインメニュー" />
        </template>
        <template #footer="{ collapsed }"><MethodSwitch v-show="!collapsed" /></template>
      </UDashboardSidebar>
      <RouterView />
    </UDashboardGroup>
    <ConfirmDialog />
  </UApp>
</template>
