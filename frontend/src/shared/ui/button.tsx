import { Button as BaseButton } from '@base-ui/react/button'
import type { ComponentProps } from 'react'
import { cn } from '@/shared/lib/cn'

const VARIANTS = {
  primary: 'border-signal bg-signal text-white hover:border-signal-deep hover:bg-signal-deep',
  secondary: 'border-ink hover:bg-ink hover:text-paper',
  danger: 'border-alarm bg-alarm text-white hover:brightness-110',
  quiet: 'border-transparent text-graphite hover:bg-sand hover:text-ink',
}

type Variant = keyof typeof VARIANTS

interface ButtonProps extends ComponentProps<typeof BaseButton> {
  variant?: Variant
  busy?: boolean
}

export const buttonClass = (variant: Variant, className?: string) =>
  cn(
    'inline-flex h-10 shrink-0 items-center justify-center gap-2 rounded-control border px-4 whitespace-nowrap transition-colors',
    'disabled:cursor-not-allowed disabled:opacity-45',
    VARIANTS[variant],
    className,
  )

export const Button = ({
  variant = 'secondary',
  busy = false,
  disabled,
  className,
  ...props
}: ButtonProps) => (
  <BaseButton
    disabled={disabled || busy}
    aria-busy={busy}
    className={buttonClass(variant, className as string)}
    {...props}
  />
)
