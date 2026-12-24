import { Select as BaseSelect } from '@base-ui/react/select'
import { Check, ChevronDown } from 'lucide-react'
import { cn } from '@/shared/lib/cn'
import { popupClass, popupItemClass } from './popup'

export interface SelectOption<T extends string> {
  value: T
  label: string
}

interface SelectProps<T extends string> {
  label: string
  options: SelectOption<T>[]
  value: T
  onChange: (value: T) => void
  className?: string
}

export const Select = <T extends string>({
  label,
  options,
  value,
  onChange,
  className,
}: SelectProps<T>) => (
  <div className={cn('grid gap-1.5', className)}>
    <BaseSelect.Root
      items={options}
      value={value}
      onValueChange={(next) => next !== null && onChange(next as T)}
    >
      <BaseSelect.Label className="font-medium">{label}</BaseSelect.Label>
      <BaseSelect.Trigger className="flex h-10 w-full items-center justify-between gap-3 rounded-control border border-pebble px-3 transition-colors hover:border-ink">
        <BaseSelect.Value className="truncate" />
        <BaseSelect.Icon>
          <ChevronDown className="size-4 text-slate" />
        </BaseSelect.Icon>
      </BaseSelect.Trigger>
      <BaseSelect.Portal>
        <BaseSelect.Positioner sideOffset={6} alignItemWithTrigger={false} className="z-50">
          <BaseSelect.Popup className={cn(popupClass, 'min-w-(--anchor-width)')}>
            <BaseSelect.List className="max-h-72 overflow-y-auto">
              {options.map((option) => (
                <BaseSelect.Item key={option.value} value={option.value} className={popupItemClass}>
                  <BaseSelect.ItemText>{option.label}</BaseSelect.ItemText>
                  <BaseSelect.ItemIndicator>
                    <Check className="size-4 text-signal" />
                  </BaseSelect.ItemIndicator>
                </BaseSelect.Item>
              ))}
            </BaseSelect.List>
          </BaseSelect.Popup>
        </BaseSelect.Positioner>
      </BaseSelect.Portal>
    </BaseSelect.Root>
  </div>
)
