import { createRootRoute, createRoute, createRouter, lazyRouteComponent } from '@tanstack/react-router'
import { AppShell } from './shell'
import { WorkspaceProvider } from './project'
import { HomePage } from '@/routes/home'
import { NotFoundPage } from '@/routes/not-found'
import { People, Profile } from '@/routes/people'
import { Events, Notes, Places, Sources, SourceProfile } from '@/routes/archive'
import { Families, FamilyProfile } from '@/routes/families'

const root = createRootRoute({
  component: () => (
    <WorkspaceProvider>
      <AppShell />
    </WorkspaceProvider>
  ),
  notFoundComponent: NotFoundPage,
})

const parent = () => root
const routes = [
  createRoute({ getParentRoute: parent, path: '/', component: HomePage }),
  createRoute({ getParentRoute: parent, path: '/personen', component: People }),
  createRoute({ getParentRoute: parent, path: '/personen/$id', component: Profile }),
  createRoute({ getParentRoute: parent, path: '/familien', component: Families }),
  createRoute({ getParentRoute: parent, path: '/familien/$id', component: FamilyProfile }),
  createRoute({ getParentRoute: parent, path: '/quellen', component: Sources }),
  createRoute({ getParentRoute: parent, path: '/quellen/$id', component: SourceProfile }),
  createRoute({ getParentRoute: parent, path: '/ereignisse', component: Events }),
  createRoute({ getParentRoute: parent, path: '/orte', component: Places }),
  createRoute({ getParentRoute: parent, path: '/notizen', component: Notes }),
  createRoute({
    getParentRoute: parent,
    path: '/stammbaum',
    validateSearch: (search): { fokus?: string } =>
      typeof search.fokus === 'string' ? { fokus: search.fokus } : {},
    component: lazyRouteComponent(() => import('@/routes/tree'), 'Tree'),
  }),
]

export const router = createRouter({ routeTree: root.addChildren(routes), scrollRestoration: true })

declare module '@tanstack/react-router' {
  interface Register {
    router: typeof router
  }
}
