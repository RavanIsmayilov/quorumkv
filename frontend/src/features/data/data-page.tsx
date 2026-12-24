import { useDeferredValue, useState } from 'react'
import { Button } from '@/shared/ui/button'
import { TextField } from '@/shared/ui/field'
import { Page } from '@/shared/ui/page'
import type { KeyRecord } from './api'
import { DeleteKeyDialog, DeleteNamespaceDialog } from './delete-dialogs'
import { KeyDialog } from './key-dialog'
import { KeyList } from './key-list'
import { NamespaceDialog } from './namespace-dialog'
import { DEFAULT_NAMESPACE, NamespaceSelect } from './namespace-select'

type OpenDialog = 'write' | 'namespace' | 'delete-namespace' | null

export function DataPage() {
  const [namespace, setNamespace] = useState(DEFAULT_NAMESPACE)
  const [search, setSearch] = useState('')
  const [dialog, setDialog] = useState<OpenDialog>(null)
  const [edited, setEdited] = useState<KeyRecord | null>(null)
  const [deleted, setDeleted] = useState<KeyRecord | null>(null)
  const prefix = useDeferredValue(search)
  const close = () => setDialog(null)

  return (
    <Page
      title="Data"
      description="Every key and its newest value. All nodes hold the same copy."
      actions={
        <>
          <Button onClick={() => setDialog('namespace')}>Create a namespace</Button>
          <Button variant="primary" onClick={() => setDialog('write')}>
            Write a key
          </Button>
        </>
      }
    >
      <div className="grid gap-6">
        <div className="flex flex-wrap items-end gap-4">
          <NamespaceSelect value={namespace} onChange={setNamespace} />
          <div className="w-full sm:w-72">
            <TextField
              label="Key starts with"
              type="search"
              placeholder="user:"
              value={search}
              onChange={(event) => setSearch(event.target.value)}
            />
          </div>
          {namespace !== DEFAULT_NAMESPACE && (
            <Button variant="quiet" onClick={() => setDialog('delete-namespace')}>
              Delete this namespace
            </Button>
          )}
        </div>
        <KeyList
          namespace={namespace}
          prefix={prefix}
          onEdit={(record) => {
            setEdited(record)
            setDialog('write')
          }}
          onDelete={setDeleted}
        />
      </div>
      <KeyDialog
        namespace={namespace}
        record={edited}
        open={dialog === 'write'}
        onClose={() => {
          close()
          setEdited(null)
        }}
      />
      <NamespaceDialog open={dialog === 'namespace'} onClose={close} onCreated={setNamespace} />
      <DeleteKeyDialog namespace={namespace} record={deleted} onClose={() => setDeleted(null)} />
      <DeleteNamespaceDialog
        name={namespace}
        open={dialog === 'delete-namespace'}
        onClose={close}
        onDeleted={() => setNamespace(DEFAULT_NAMESPACE)}
      />
    </Page>
  )
}
