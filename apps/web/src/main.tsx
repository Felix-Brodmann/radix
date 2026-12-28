import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { RouterProvider } from '@tanstack/react-router'
import { QueryClientProvider } from '@tanstack/react-query'
import { createQueryClient } from '@/api/queries'
import { router } from '@/app/router'
import '@/styles/index.css'

const container = document.getElementById('root')

if (!container) {
  throw new Error('Das Root-Element der Anwendung fehlt.')
}

const root = createRoot(container)

async function start() {
  // Keep the build flags at the import so Vite can omit the demo bundle in production.
  if (import.meta.env.DEV || import.meta.env.MODE === 'mock') {
    const { startMockApi } = await import('@/mocks/browser')
    await startMockApi()
  }

  root.render(
    <StrictMode>
      <QueryClientProvider client={createQueryClient()}>
        <RouterProvider router={router} />
      </QueryClientProvider>
    </StrictMode>,
  )
}

void start().catch((error: unknown) => {
  console.error(error)
  root.render(<p role="alert" className="page">Radix konnte nicht gestartet werden. Lade die Seite erneut.</p>)
})
