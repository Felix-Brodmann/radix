import { setupWorker } from 'msw/browser'
import { apiPath } from '@/api/client'
import { handlers } from './handlers'

export async function startMockApi() {
  await setupWorker(...handlers).start({
    onUnhandledRequest(request, print) {
      const url = new URL(request.url)
      if (url.origin === window.location.origin && url.pathname.startsWith(apiPath + '/')) {
        print.error()
      }
    },
  })
}
