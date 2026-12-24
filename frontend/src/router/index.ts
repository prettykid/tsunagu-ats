import { createRouter, createWebHistory } from 'vue-router'
import ApplicantsPage from '../pages/ApplicantsPage.vue'
import CandidatePage from '../pages/CandidatePage.vue'
import ExcludedPage from '../pages/ExcludedPage.vue'
import HomePage from '../pages/HomePage.vue'
import JobDetailPage from '../pages/JobDetailPage.vue'
import JobsPage from '../pages/JobsPage.vue'
import NotFoundPage from '../pages/NotFoundPage.vue'
import RegisterPage from '../pages/RegisterPage.vue'
import TalentPoolPage from '../pages/TalentPoolPage.vue'

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', component: HomePage },
    { path: '/jobs', component: JobsPage },
    { path: '/jobs/:id(\\d+)', component: JobDetailPage, props: (route) => ({ id: Number(route.params.id) }) },
    { path: '/applicants', component: ApplicantsPage },
    { path: '/applicants/new', component: RegisterPage },
    {
      path: '/candidates/:id(\\d+)',
      component: CandidatePage,
      props: (route) => ({
        id: Number(route.params.id),
        from: route.query.from,
        jobId: Number(route.query.jobId) || undefined,
      }),
    },
    { path: '/talent-pool', component: TalentPoolPage },
    { path: '/excluded', component: ExcludedPage },
    { path: '/:path(.*)*', component: NotFoundPage },
  ],
})
