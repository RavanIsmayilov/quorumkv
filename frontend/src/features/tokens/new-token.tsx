import { Check, Copy } from 'lucide-react'
import { useState } from 'react'
import { Button } from '@/shared/ui/button'
import { DialogActions } from '@/shared/ui/dialog'

export function NewToken({ value, onClose }: { value: string; onClose: () => void }) {
  const [copied, setCopied] = useState(false)
  const copy = () =>
    navigator.clipboard.writeText(value).then(
      () => setCopied(true),
      () => setCopied(false),
    )
  return (
    <div className="grid gap-5">
      <p>Copy the token now. Only its hash is stored, so nobody can show it again.</p>
      <code className="rounded-control bg-sand p-3 font-mono text-sm break-all select-all">
        {value}
      </code>
      <DialogActions>
        <Button onClick={copy}>
          {copied ? <Check className="size-4" /> : <Copy className="size-4" />}
          {copied ? 'Copied' : 'Copy'}
        </Button>
        <Button variant="primary" onClick={onClose}>
          Done
        </Button>
      </DialogActions>
    </div>
  )
}
