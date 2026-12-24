import { createFileRoute } from '@tanstack/react-router'
import { SnapshotsPage } from '@/features/snapshots/snapshots-page'

export const Route = createFileRoute('/snapshots')({ component: SnapshotsPage })
