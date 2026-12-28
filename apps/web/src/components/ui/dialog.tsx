import * as Dialog from '@radix-ui/react-dialog'
import { X } from 'lucide-react'
import { useState, type ReactNode } from 'react'

type Props = {
  title: string
  close: () => void
  children: ReactNode
  drawer?: boolean
  wide?: boolean
}

export function Modal({ title, close, children, drawer, wide }: Props) {
  const [trigger] = useState(() => document.activeElement)
  const heading = (
    <Dialog.Title className={drawer ? 'sr-only' : 'font-serif text-2xl font-semibold'}>
      {title}
    </Dialog.Title>
  )
  const closeButton = <Dialog.Close className="icon-btn close" aria-label="Schließen"><X /></Dialog.Close>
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
          className={drawer ? 'dialog drawer' : wide ? 'dialog dialog-wide' : 'dialog'}
          aria-describedby={undefined}
          onCloseAutoFocus={(event) => {
            event.preventDefault()
            if (trigger instanceof HTMLElement && trigger.isConnected) trigger.focus()
          }}
        >
          {wide ? <div className="dialog-heading">{heading}{closeButton}</div> : heading}
          {children}
          {!wide && closeButton}
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  )
}
