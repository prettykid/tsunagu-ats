<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import MethodSwitch from './components/MethodSwitch.vue'

const route = useRoute()
const menu = [
  { to: '/jobs', label: '求人一覧' },
  { to: '/applicants', label: '応募者一覧' },
  { to: '/talent-pool', label: 'タレントプール' },
  { to: '/excluded', label: 'プール対象外' },
]
/** 応募者の詳細では、遷移元のメニューを選択中にする。 */
const active = computed(() => {
  if (!route.path.startsWith('/candidates/')) return route.path
  return { job: '/jobs', pool: '/talent-pool', excluded: '/excluded' }[String(route.query.from)] ?? '/applicants'
})
</script>

<template>
  <div class="layout">
    <aside>
      <RouterLink to="/" class="brand">Tsunagu ATS</RouterLink>
      <nav aria-label="メインメニュー">
        <RouterLink v-for="m in menu" :key="m.to" :to="m.to" :class="{ active: active.startsWith(m.to) }">
          {{ m.label }}
        </RouterLink>
      </nav>
      <MethodSwitch />
    </aside>
    <main><RouterView /></main>
  </div>
</template>

<style scoped>
.layout {
  display: grid;
  grid-template-columns: 216px minmax(0, 1fr);
  min-height: 100vh;
}
aside {
  padding: 28px 12px;
  border-right: 1px solid var(--line);
  background: #fff;
}
a {
  color: inherit;
  text-decoration: none;
}
.brand {
  display: block;
  padding: 0 16px 20px;
  font-size: 20px;
  font-weight: 700;
}
nav a {
  display: block;
  padding: 10px 16px;
  margin-bottom: 4px;
  border-radius: 6px;
}
nav a:hover {
  background: #f6f7f9;
}
nav a.active {
  background: var(--el-color-primary-light-9);
  color: var(--el-color-primary-dark-2);
  font-weight: 700;
}
main {
  width: 100%;
  max-width: 1200px;
  padding: 40px 36px;
}
@media (max-width: 720px) {
  .layout {
    grid-template-columns: minmax(0, 1fr);
    grid-template-rows: auto 1fr;
  }
  aside {
    padding: 12px;
    border-right: 0;
    border-bottom: 1px solid var(--line);
  }
  .brand {
    padding-bottom: 8px;
  }
  nav {
    display: flex;
    flex-wrap: wrap;
  }
  main {
    padding: 24px 16px;
  }
}
</style>
