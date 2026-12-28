import { Link } from '@tanstack/react-router'
import { ArrowLeft } from 'lucide-react'
import { Button } from '@/components/ui/button'

export function ProjectStatusPage() {
  return (
    <section className="space-y-6 border-t border-border pt-6">
      <div className="space-y-2">
        <h1 className="font-serif text-3xl leading-9 font-medium">Projektstand</h1>
        <p className="max-w-md text-sm/6 text-muted-foreground">
          Etappe 0 schafft die technische Grundlage für den Prototyp. Die Ansichten
          für die Familienforschung folgen in Etappe 1.
        </p>
      </div>
      <Button asChild variant="outline">
        <Link to="/">
          <ArrowLeft aria-hidden="true" /> Zur Startseite
        </Link>
      </Button>
    </section>
  )
}
