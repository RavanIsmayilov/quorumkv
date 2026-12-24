import type { ReactNode } from 'react'
import { cn } from '@/shared/lib/cn'

export interface Column<T> {
  header: string
  cell: (row: T) => ReactNode
  className?: string
}

interface DataTableProps<T> {
  label: string
  rows: T[]
  rowKey: (row: T) => string
  columns: Column<T>[]
}

export const DataTable = <T,>({ label, rows, rowKey, columns }: DataTableProps<T>) => (
  <table aria-label={label} className="w-full border-b border-rule max-md:block">
    <thead className="max-md:sr-only">
      <tr>
        {columns.map(({ header, className }) => (
          <th
            key={header}
            scope="col"
            className={cn('py-3 pr-6 text-left font-normal text-slate last:pr-0', className)}
          >
            {header}
          </th>
        ))}
      </tr>
    </thead>
    <tbody className="max-md:block">
      {rows.map((row) => (
        <tr
          key={rowKey(row)}
          className="border-t border-rule max-md:flex max-md:flex-wrap max-md:items-center max-md:gap-x-5 max-md:gap-y-1 max-md:py-4"
        >
          {columns.map(({ header, cell, className }) => (
            <td
              key={header}
              className={cn('py-3 pr-6 align-middle last:pr-0 max-md:p-0', className)}
            >
              {cell(row)}
            </td>
          ))}
        </tr>
      ))}
    </tbody>
  </table>
)
