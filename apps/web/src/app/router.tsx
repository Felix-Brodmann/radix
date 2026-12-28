import { createRootRoute, createRoute, createRouter, Outlet } from '@tanstack/react-router'
import { HomePage } from '@/routes/home'
import { NotFoundPage } from '@/routes/not-found'
import { ProjectStatusPage } from '@/routes/project-status'

const rootRoute = createRootRoute({
  component: () => (
    <main className="mx-auto max-w-3xl px-4 py-16 sm:px-6 sm:py-24 lg:px-8">
      <Outlet />
    </main>
  ),
  notFoundComponent: NotFoundPage,
})

const homeRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/',
  component: HomePage,
})

const projectStatusRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/projektstand',
  component: ProjectStatusPage,
})

export const router = createRouter({
  routeTree: rootRoute.addChildren([homeRoute, projectStatusRoute]),
})

declare module '@tanstack/react-router' {
  interface Register {
    router: typeof router
  }
}
