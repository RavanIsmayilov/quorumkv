import { type ComponentProps, type ReactNode, useId } from 'react'
import { cn } from '@/shared/lib/cn'

const controlClass =
  'w-full rounded-control border border-pebble bg-transparent px-3 transition-colors placeholder:text-slate/70 hover:border-ink'

interface FieldProps {
  label: string
  hint?: string
  children: (control: { id: string; 'aria-describedby'?: string }) => ReactNode
}

function Field({ label, hint, children }: FieldProps) {
  const id = useId()
  const hintId = `${id}-hint`
  return (
    <div className="grid gap-1.5">
      <label htmlFor={id} className="font-medium">
        {label}
      </label>
      {children({ id, 'aria-describedby': hint && hintId })}
      {hint && (
        <p id={hintId} className="text-sm text-slate">
          {hint}
        </p>
      )}
    </div>
  )
}

type TextFieldProps = ComponentProps<'input'> & Omit<FieldProps, 'children'>

export const TextField = ({ label, hint, className, ...input }: TextFieldProps) => (
  <Field label={label} hint={hint}>
    {(control) => (
      <input
        {...control}
        autoComplete="off"
        spellCheck={false}
        {...input}
        className={cn(controlClass, 'h-10', className)}
      />
    )}
  </Field>
)

type CodeFieldProps = ComponentProps<'textarea'> & Omit<FieldProps, 'children'>

export const CodeField = ({ label, hint, className, ...textarea }: CodeFieldProps) => (
  <Field label={label} hint={hint}>
    {(control) => (
      <textarea
        {...control}
        spellCheck={false}
        {...textarea}
        className={cn(
          controlClass,
          'min-h-28 resize-y py-2 font-mono text-sm leading-6',
          className,
        )}
      />
    )}
  </Field>
)
