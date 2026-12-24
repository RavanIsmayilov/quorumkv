import { Link } from '@tanstack/react-router'
import { buttonClass } from '@/shared/ui/button'
import { Page } from '@/shared/ui/page'

export const NotFound = () => (
  <Page
    title="This page does not exist"
    description="The link may be old, or the address may have a typing mistake."
  >
    <Link to="/" className={buttonClass('primary', 'justify-self-start')}>
      Open the cluster
    </Link>
  </Page>
)
