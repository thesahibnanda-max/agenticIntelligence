import type { ReactNode } from 'react'

export interface Column<Row> {
  name: string
  explanation?: string
  show: (row: Row) => ReactNode
  isText?: boolean
}

export function Table<Row>({ columns, rows, keyOf }: { columns: readonly Column<Row>[]; rows: readonly Row[]; keyOf: (row: Row) => string }) {
  const [first, ...others] = columns
  return (
    <>
      <table className="hidden w-full md:table">
        <thead>
          <tr className="border-b align-bottom">
            {columns.map(({ name, explanation, isText }) => (
              <th key={name} scope="col" className={`px-3 py-3 font-semibold first:pl-6 last:pr-6 ${isText ? 'text-left' : 'text-right'}`}>
                {name}
                {explanation && <span className="small block font-normal text-faint">{explanation}</span>}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rows.map((row) => (
            <tr key={keyOf(row)} className="border-b last:border-0">
              {columns.map(({ name, show, isText }) => (
                <td key={name} className={`px-3 py-3.5 first:pl-6 last:pr-6 ${isText ? 'text-left' : 'text-right'}`}>
                  {show(row)}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
      <ul className="divide-y md:hidden">
        {rows.map((row) => (
          <li key={keyOf(row)} className="px-5 py-4">
            <div className="text-lg">{first?.show(row)}</div>
            <dl className="mt-2 grid gap-1">
              {others.map(({ name, show }) => (
                <div key={name} className="flex justify-between gap-4">
                  <dt className="text-faint">{name}</dt>
                  <dd className="text-right">{show(row)}</dd>
                </div>
              ))}
            </dl>
          </li>
        ))}
      </ul>
    </>
  )
}
