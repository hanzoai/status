import { useState, useEffect, useCallback, type ReactNode } from 'react'
import { Input } from '@/components/ui'
import { Search } from 'lucide-react'
import { getConfig } from '@/lib/config'

interface SearchBarProps {
  onSearch: (query: string) => void
  onFilterChange: (filter: string) => void
  onSortChange: (sort: string) => void
  actions?: ReactNode
}

const filterOptions = [
  { label: 'All', value: 'none' },
  { label: 'Failing', value: 'failing' },
  { label: 'Unstable', value: 'unstable' },
]

const sortOptions = [
  { label: 'Group', value: 'group' },
  { label: 'Name', value: 'name' },
  { label: 'Health', value: 'health' },
]

export function SearchBar({ onSearch, onFilterChange, onSortChange, actions }: SearchBarProps) {
  const [query, setQuery] = useState('')
  const [filter, setFilter] = useState('none')
  const [sort, setSort] = useState('group')

  useEffect(() => {
    const cfg = getConfig()
    const storedFilter = localStorage.getItem('gatus:filter-by') || cfg.defaultFilterBy || 'none'
    const storedSort = localStorage.getItem('gatus:sort-by') || cfg.defaultSortBy || 'group'
    setFilter(storedFilter)
    setSort(storedSort)
    onFilterChange(storedFilter)
    onSortChange(storedSort)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const handleFilterChange = useCallback(
    (value: string) => {
      setFilter(value)
      localStorage.setItem('gatus:filter-by', value)
      onFilterChange(value)
    },
    [onFilterChange],
  )

  const handleSortChange = useCallback(
    (value: string) => {
      setSort(value)
      localStorage.setItem('gatus:sort-by', value)
      onSortChange(value)
    },
    [onSortChange],
  )

  return (
    <div className="flex flex-col gap-2.5 sm:flex-row sm:items-center">
      <div className="relative flex-1">
        <Search className="pointer-events-none absolute left-3 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-muted-foreground/70" />
        <Input
          placeholder="Search endpoints..."
          value={query}
          onChangeText={(text: string) => {
            setQuery(text)
            onSearch(text)
          }}
          className="w-full pl-9"
          size="$3"
        />
      </div>

      <div className="flex flex-wrap items-center gap-2">
        <div className="flex items-center gap-1.5">
          <span className="text-xs font-medium text-muted-foreground">Filter</span>
          <select
            aria-label="Filter endpoints"
            value={filter}
            onChange={(e) => handleFilterChange(e.target.value)}
            className="h-9 cursor-pointer rounded-md border border-border bg-secondary/60 px-2.5 text-[13px] font-medium text-foreground transition-colors hover:bg-accent focus:outline-none focus:ring-1 focus:ring-ring"
          >
            {filterOptions.map((o) => (
              <option key={o.value} value={o.value} className="bg-popover text-popover-foreground">
                {o.label}
              </option>
            ))}
          </select>
        </div>

        <div className="flex items-center gap-1.5">
          <span className="text-xs font-medium text-muted-foreground">Sort</span>
          <select
            aria-label="Sort endpoints"
            value={sort}
            onChange={(e) => handleSortChange(e.target.value)}
            className="h-9 cursor-pointer rounded-md border border-border bg-secondary/60 px-2.5 text-[13px] font-medium text-foreground transition-colors hover:bg-accent focus:outline-none focus:ring-1 focus:ring-ring"
          >
            {sortOptions.map((o) => (
              <option key={o.value} value={o.value} className="bg-popover text-popover-foreground">
                {o.label}
              </option>
            ))}
          </select>
        </div>

        {actions && <div className="flex items-center gap-1.5">{actions}</div>}
      </div>
    </div>
  )
}
