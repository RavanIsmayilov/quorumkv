import { Switch as BaseSwitch } from '@base-ui/react/switch'

interface SwitchProps {
  label: string
  checked: boolean
  onChange: (checked: boolean) => void
}

export const Switch = ({ label, checked, onChange }: SwitchProps) => (
  <BaseSwitch.Root
    aria-label={label}
    checked={checked}
    onCheckedChange={onChange}
    className="flex h-6 w-11 shrink-0 cursor-pointer items-center rounded-full border border-current p-0.5 transition-colors data-checked:border-signal data-checked:bg-signal"
  >
    <BaseSwitch.Thumb className="size-4.5 rounded-full bg-current transition-transform data-checked:translate-x-5 data-checked:bg-white" />
  </BaseSwitch.Root>
)
