import type { ReactNode } from 'react'

interface PageProps {
  title: string
  description: ReactNode
  actions?: ReactNode
  children: ReactNode
}

export const Page = ({ title, description, actions, children }: PageProps) => (
  <main className="grid gap-8 px-5 pt-10 pb-16 sm:px-10">
    <header className="flex flex-wrap items-end justify-between gap-x-10 gap-y-5">
      <div>
        <h1 className="text-[40px] leading-none tracking-[-0.035em] sm:text-[48px]">{title}</h1>
        <p className="mt-4 max-w-xl text-lg leading-normal text-graphite">{description}</p>
      </div>
      {actions && <div className="flex flex-wrap gap-2">{actions}</div>}
    </header>
    {children}
  </main>
)
