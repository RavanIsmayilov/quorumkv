import { Checkbox } from '@base-ui/react/checkbox'
import { CheckboxGroup } from '@base-ui/react/checkbox-group'
import { Check } from 'lucide-react'
import { useId } from 'react'
import { PERMISSIONS } from './permissions'

function PermissionOption({ value, label }: { value: string; label: string }) {
  const id = useId()
  return (
    <div className="flex items-center gap-2.5">
      <Checkbox.Root
        id={id}
        value={value}
        className="grid size-5 shrink-0 cursor-pointer place-items-center rounded-control border border-ink data-checked:border-signal data-checked:bg-signal"
      >
        <Checkbox.Indicator className="text-white">
          <Check className="size-3.5" strokeWidth={3} />
        </Checkbox.Indicator>
      </Checkbox.Root>
      <label htmlFor={id} className="cursor-pointer">
        {label}
      </label>
    </div>
  )
}

interface PermissionPickerProps {
  value: string[]
  onChange: (permissions: string[]) => void
}

export function PermissionPicker({ value, onChange }: PermissionPickerProps) {
  const labelId = useId()
  return (
    <div>
      <p id={labelId} className="mb-2 font-medium">
        The token may
      </p>
      <CheckboxGroup
        aria-labelledby={labelId}
        value={value}
        onValueChange={onChange}
        className="grid gap-x-4 gap-y-2.5 sm:grid-cols-2"
      >
        {PERMISSIONS.map((permission) => (
          <PermissionOption key={permission.value} {...permission} />
        ))}
      </CheckboxGroup>
    </div>
  )
}
