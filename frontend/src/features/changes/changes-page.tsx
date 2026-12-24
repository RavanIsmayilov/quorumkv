import { useState } from 'react'
import { DEFAULT_NAMESPACE, NamespaceSelect } from '@/features/data/namespace-select'
import { ChangeList } from './change-list'
import { useChanges } from './use-changes'

function ChangeFeed({ namespace }: { namespace: string }) {
  const { changes, source } = useChanges(namespace)
  return (
    <section className="flex-1 rounded-t-sheet bg-ink px-5 pt-8 pb-12 text-paper sm:px-10">
      <h2 className="text-2xl tracking-tight">Newest first</h2>
      <p role="status" className="mt-1 mb-5 text-fog">
        {source ? `${source} sends them to this page` : 'Looking for a node that is running'}
      </p>
      {changes.length ? (
        <ChangeList changes={changes} />
      ) : (
        <p className="border-t border-coal py-8 text-mist">
          Nothing has changed yet. Write a key and it shows up here at once.
        </p>
      )}
    </section>
  )
}

export function ChangesPage() {
  const [namespace, setNamespace] = useState(DEFAULT_NAMESPACE)
  return (
    <main className="flex flex-1 flex-col gap-9 pt-10">
      <header className="flex flex-wrap items-end justify-between gap-x-10 gap-y-5 px-5 sm:px-10">
        <div>
          <h1 className="text-[40px] leading-none tracking-[-0.035em] sm:text-[48px]">
            Live changes
          </h1>
          <p className="mt-4 max-w-xl text-lg leading-normal text-graphite">
            Any node can send this list. If it stops, the next one goes on from the same place.
          </p>
        </div>
        <NamespaceSelect value={namespace} onChange={setNamespace} />
      </header>
      <ChangeFeed key={namespace} namespace={namespace} />
    </main>
  )
}
