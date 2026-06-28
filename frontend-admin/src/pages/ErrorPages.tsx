import { Link } from 'react-router'
import { ShieldX, FileQuestion } from 'lucide-react'
import { StateBlock } from '../components/ui/StateBlock'

export function ForbiddenPage() {
  return (
    <div className="grid min-h-full place-items-center px-6">
      <StateBlock
        icon={<ShieldX className="size-10 text-critical" />}
        title="Access denied"
        description="Your role does not have permission to view this page."
        action={
          <Link to="/" className="text-sm text-brand hover:underline">
            Back to overview
          </Link>
        }
      />
    </div>
  )
}

export function NotFoundPage() {
  return (
    <div className="grid min-h-full place-items-center px-6">
      <StateBlock
        icon={<FileQuestion className="size-10 text-muted" />}
        title="Page not found"
        description="The page you’re looking for doesn’t exist."
        action={
          <Link to="/" className="text-sm text-brand hover:underline">
            Back to overview
          </Link>
        }
      />
    </div>
  )
}
