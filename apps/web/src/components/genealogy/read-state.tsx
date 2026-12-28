import { Button } from '@/components/ui/button'

export function ReadState({ loading, failure, retry }: {
  loading: string
  failure: string
  retry?: () => void
}) {
  return (
    <div className="page">
      {retry ? (
        <div className="panel stack">
          <p role="alert">{failure}</p>
          <Button variant="outline" onClick={retry}>Erneut versuchen</Button>
        </div>
      ) : <p role="status">{loading}</p>}
    </div>
  )
}
