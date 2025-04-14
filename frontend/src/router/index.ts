import { createRouter, createWebHistory } from "vue-router";

import LoginPage from "../views/LoginPage.vue";
import HomePage from "@/views/HomePage.vue";
import LandingPage from "@/views/LandingPage.vue";
import Register from "@/views/Register.vue";

const routes = [
  {
    path: "/",
    redirect: "/landingpage",
  },
  {
    path: "/LandingPage",
    component: LandingPage,
  },
  {
    path: "/login",
    component: LoginPage,
  },
  {
    path: "/homepage",
    component: HomePage,
  },
  {
    path: "/register",
    component: Register,
  },
];

const router = createRouter({
  history: createWebHistory(),
  routes,
});

router.beforeEach((to, from, next) => {
  const token = localStorage.getItem("token");
  console.log(token);

  if (to.path === "/homepage" && !token) {
    next("/login");
  } else {
    next();
  }
});

export default router;
