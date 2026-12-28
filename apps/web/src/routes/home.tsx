import { Link } from '@tanstack/react-router'
import { ArrowRight } from 'lucide-react'
import { Button } from '@/components/ui/button'

export function HomePage() {
  return (
    <section className="space-y-6 border-t border-border pt-6">
      <div className="space-y-2">
        <h1 className="font-serif text-3xl leading-9 font-medium">Ahnenforschung</h1>
        <p className="max-w-md text-sm/6 text-muted-foreground">
          Die Projektgrundlage steht. Als Nächstes entsteht der interaktive Prototyp
          für Personen, Stammbäume und Quellen.
        </p>
      </div>
      <Button asChild>
        <Link to="/projektstand">
          Projektstand ansehen <ArrowRight aria-hidden="true" />
        </Link>
      </Button>
    </section>
  )
}
