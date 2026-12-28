import * as Dialog from '@radix-ui/react-dialog'
import { X } from 'lucide-react'
import { useState, type ReactNode } from 'react'

type Props = {
  title: string
  close: () => void
  children: ReactNode
  drawer?: boolean
}

export function Modal({ title, close, children, drawer }: Props) {
  const [trigger] = useState(() => document.activeElement)
  return (
    <Dialog.Root
      open
      onOpenChange={(open) => {
        if (!open) close()
      }}
    >
      <Dialog.Portal>
        <Dialog.Overlay className="overlay" />
        <Dialog.Content
          className={drawer ? 'dialog drawer' : 'dialog'}
          aria-describedby={undefined}
          onCloseAutoFocus={(event) => {
            event.preventDefault()
            if (trigger instanceof HTMLElement && trigger.isConnected) trigger.focus()
          }}
        >
          <Dialog.Title className={drawer ? 'sr-only' : 'font-serif text-2xl font-semibold'}>
            {title}
          </Dialog.Title>
          {children}
          <Dialog.Close className="icon-btn close" aria-label="Schließen">
            <X />
          </Dialog.Close>
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  )
}
