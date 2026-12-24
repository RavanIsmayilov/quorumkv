import { plural } from '@/shared/lib/format'
import { Select } from '@/shared/ui/select'
import { useNamespaces } from './api'

export const DEFAULT_NAMESPACE = 'default'

interface NamespaceSelectProps {
  value: string
  onChange: (name: string) => void
}

export function NamespaceSelect({ value, onChange }: NamespaceSelectProps) {
  const { data = [] } = useNamespaces()
  const options = data.map(({ name, keys }) => ({
    value: name,
    label: `${name}, ${plural(keys, 'key')}`,
  }))
  if (!options.some((option) => option.value === value)) options.push({ value, label: value })
  return (
    <Select
      label="Namespace"
      className="w-full sm:w-72"
      options={options}
      value={value}
      onChange={onChange}
    />
  )
}
