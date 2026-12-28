import { Link } from '@tanstack/react-router'
import { Button } from '@/components/ui/button'

export function NotFoundPage() {
  return (
    <section className="space-y-6 border-t border-border pt-6">
      <h1 className="font-serif text-3xl leading-9 font-medium">Seite nicht gefunden</h1>
      <Button asChild variant="outline">
        <Link to="/">Zur Startseite</Link>
      </Button>
    </section>
  )
}
