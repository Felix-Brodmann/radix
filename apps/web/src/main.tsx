import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { RouterProvider } from '@tanstack/react-router'
import { router } from '@/app/router'
import '@/styles/index.css'

const container = document.getElementById('root')

if (!container) {
  throw new Error('Das Root-Element der Anwendung fehlt.')
}

createRoot(container).render(
  <StrictMode>
    <RouterProvider router={router} />
  </StrictMode>,
)
