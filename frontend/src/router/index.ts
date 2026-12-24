import { createRouter, createWebHistory } from 'vue-router'
import HomePage from '../pages/HomePage.vue'
import PendingPage from '../pages/PendingPage.vue'

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', component: HomePage },
    { path: '/jobs', component: PendingPage, props: { title: '求人' } },
    { path: '/applicants', component: PendingPage, props: { title: '応募者' } },
    { path: '/talent-pool', component: PendingPage, props: { title: 'タレントプール' } },
    { path: '/:path(.*)*', component: PendingPage, props: { title: 'ページが見つかりません', notFound: true } },
  ],
})
