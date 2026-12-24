import { createRouter, createWebHistory } from 'vue-router'
import HomePage from '../pages/HomePage.vue'
import JobDetailPage from '../pages/JobDetailPage.vue'
import JobsPage from '../pages/JobsPage.vue'
import PendingPage from '../pages/PendingPage.vue'

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', component: HomePage },
    { path: '/jobs', component: JobsPage },
    { path: '/jobs/:id(\\d+)', component: JobDetailPage, props: (route) => ({ id: Number(route.params.id) }) },
    { path: '/applicants', component: PendingPage, props: { title: '応募者' } },
    { path: '/talent-pool', component: PendingPage, props: { title: 'タレントプール' } },
    { path: '/:path(.*)*', component: PendingPage, props: { title: 'ページが見つかりません', notFound: true } },
  ],
})
