import { createRouter, createWebHistory, type RouteLocationNormalized, type RouteRecordRaw } from "vue-router";

const routes: RouteRecordRaw[] = [
  {
    path: '/admin/login',
    name: 'AdminLogin',
    component: () => import('@/pages/Admin/AdminLoginPage.vue'),
  },
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/pages/Auth/AuthPage.vue'),
  },
  {
    path: '/',
    component: () => import('@/components/Layout/Layout.vue'),
    children: [
      {
        path: '',
        name: 'Home',
        component: () => import('@/pages/Home/HomePage.vue'),
      },
      {
        path: 'explore',
        name: 'Explore',
        component: () => import('@/pages/Explore/ExplorePage.vue'),
      },
      {
        path: 'detail/:id',
        name: 'Detail',
        component: () => import('@/pages/Detail/DetailPage.vue'),
      },
      {
        path: "compare",
        name: "Compare",
        component: () => import("@/pages/Compare/ComparePage.vue"),
      },
      {
        path: 'favorites',
        name: 'Favorites',
        component: () => import('@/pages/Favorites/FavoritesPage.vue'),
        meta: { requiresAuth: true },
      },
      {
        path: 'statistics',
        name: 'Statistics',
        component: () => import('@/pages/Statistics/StatisticsPage.vue'),
      },
      {
        path: 'quiz',
        name: 'Quiz',
        component: () => import('@/pages/Quiz/QuizPage.vue'),
      },
      {
        path: 'report',
        name: 'Report',
        component: () => import('@/pages/Report/ReportPage.vue'),
        meta: { requiresAuth: true },
      },
      {
        path: 'submit',
        name: 'Submit',
        component: () => import('@/pages/Submit/SubmitPage.vue'),
        meta: { requiresAuth: true },
      },
      {
        path: 'my-submissions',
        name: 'MySubmissions',
        component: () => import('@/pages/Submit/MySubmissionsPage.vue'),
        meta: { requiresAuth: true },
      },
      // Admin routes
      {
        path: 'admin',
        component: () => import('@/pages/Admin/AdminLayout.vue'),
        meta: { requiresAuth: true, requiresAdmin: true },
        children: [
          {
            path: '',
            name: 'AdminDashboard',
            component: () => import('@/pages/Admin/DashboardPage.vue'),
          },
          {
            path: 'models',
            name: 'AdminModels',
            component: () => import('@/pages/Admin/ModelsPage.vue'),
          },
          {
            path: 'garments',
            name: 'AdminGarments',
            component: () => import('@/pages/Admin/GarmentsPage.vue'),
          },
          {
            path: 'garments/new',
            name: 'AdminGarmentCreate',
            component: () => import('@/pages/Admin/GarmentEditPage.vue'),
          },
          {
            path: 'garments/:id/edit',
            name: 'AdminGarmentEdit',
            component: () => import('@/pages/Admin/GarmentEditPage.vue'),
          },
          {
            path: 'submissions',
            name: 'AdminSubmissions',
            component: () => import('@/pages/Admin/SubmissionsPage.vue'),
          },
          {
            path: 'comments',
            name: 'AdminComments',
            component: () => import('@/pages/Admin/CommentsPage.vue'),
          },
          {
            path: 'annotations',
            name: 'AdminAnnotations',
            component: () => import('@/pages/Admin/AnnotationAdminPage.vue'),
          },
        ],
      },
    ],
  },
  {
    // 404 重定向
    path: '/:pathMatch(.*)*',
    redirect: '/',
  },
]

export let exploreScrollTop: number | undefined;

const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior(to, from, savedPosition) {
    exploreScrollTop = to.name === "Explore" ? savedPosition?.top : undefined;
    if (to.name === "Explore" && (savedPosition || to.path === from.path)) return false;
    // 切页动效过后由新页面归位，同页导航直接归位。
    if (document.querySelector(".page-leave-active")) return false;
    return { top: 0, behavior: "instant" };
  },
})

export function loginLocation(destination: RouteLocationNormalized) {
  return {
    name: destination.meta.requiresAdmin ? "AdminLogin" : "Login",
    query: { redirect: destination.fullPath },
  };
}

export function loginReturnPath(value: unknown, admin = false): string {
  const fallback = admin ? "/admin" : "/";
  if (typeof value !== "string" || !/^\/(?![/\\])/.test(value)) return fallback;
  const destination = router.resolve(value);
  if (!destination.name || destination.name === "Login" || destination.name === "AdminLogin") return fallback;
  return Boolean(destination.meta.requiresAdmin) === admin ? destination.fullPath : fallback;
}

// 登录守卫
router.beforeEach((to, _from, next) => {
  const token = localStorage.getItem('token')

  // 管理员登录页：已登录管理员直接进后台
  if (to.path === '/admin/login') {
    const userStr = localStorage.getItem('user')
    if (token && userStr) {
      try {
        const user = JSON.parse(userStr) as { role?: string }
        if (user.role === 'admin') {
          next(loginReturnPath(to.query.redirect, true));
          return
        }
      } catch {
        // 解析失败，允许继续显示登录页
      }
    }
    next()
    return
  }

  if (to.path === '/login') {
    if (token) {
      next(loginReturnPath(to.query.redirect));
    } else {
      next()
    }
    return
  }

  if (to.meta.requiresAuth && !token) {
    next(loginLocation(to));
    return
  }

  if (to.meta.requiresAdmin) {
    const userStr = localStorage.getItem('user')
    if (!userStr) {
      next(loginLocation(to));
      return
    }
    try {
      const user = JSON.parse(userStr) as { role?: string }
      if (user.role !== 'admin') {
        next('/')
        return
      }
    } catch {
      next(loginLocation(to));
      return
    }
  }

  next()
})

export default router
