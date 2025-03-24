import { createRouter, createWebHistory } from 'vue-router'

import LoginPage from '../views/LoginPage.vue'
import HomePage from '@/views/HomePage.vue'
import LandingPage from '@/views/LandingPage.vue'

const routes = [
  {
    path: '/',
    redirect: '/login' 
  },
  {
    path: '/login',
    component: LoginPage
  },
  {
    path: '/homepage',
    component: HomePage
  },
  {
    path: '/LandingPage',
    component: LandingPage
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

router.beforeEach((to, from, next) => {
  const token = localStorage.getItem('token')
  console.log(token)

  if (to.path === '/homepage' && !token) {
    next('/login')
  } else {
    next()
  }
})


export default router