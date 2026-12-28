import { useState, useEffect, useMemo, useCallback } from 'react'
import { Button, Card } from '@/components/ui'
import {
  Activity,
  Timer,
  RefreshCw,
  AlertCircle,
  ChevronDown,
  ChevronRight,
  ChevronsUpDown,
  CheckCircle2,
} from 'lucide-react'
import { fetchEndpointStatuses, fetchSuiteStatuses } from '@/lib/api'
import type { EndpointStatus, EndpointResult, Announcement, SuiteStatus } from '@/lib/types'
import { Header } from './header'
import { Footer } from './footer'
import { Loading } from './loading'
import { EndpointCard } from './endpoint-card'
import { SuiteCard } from './suite-card'
import { SearchBar } from './search-bar'
import { Settings } from './settings'
import { Tooltip } from './tooltip'
import { AnnouncementBanner, PastAnnouncements } from './announcement-banner'

const RESULT_PAGE_SIZE = 50

interface DashboardProps {
  announcements: Announcement[]
  navigate: (path: string) => void
}

export function Dashboard({ announcements, navigate }: DashboardProps) {
  const [endpoints, setEndpoints] = useState<EndpointStatus[]>([])
  const [suites, setSuites] = useState<SuiteStatus[]>([])
  const [loading, setLoading] = useState(false)
  const [searchQuery, setSearchQuery] = useState('')
  const [filter, setFilter] = useState('none')
  const [sortBy, setSortBy] = useState('group')
  const [showAvgResponseTime, setShowAvgResponseTime] = useState(true)
  const [collapsedGroups, setCollapsedGroups] = useState<Set<string>>(new Set())

  const [tooltipResult, setTooltipResult] = useState<EndpointResult | null>(null)
  const [tooltipAnchor, setTooltipAnchor] = useState<HTMLElement | null>(null)
  const [tooltipPersistent, setTooltipPersistent] = useState(false)

  useEffect(() => {
    const stored = localStorage.getItem('gatus:show-average-response-time')
    setShowAvgResponseTime(stored !== 'false')
    try {
      const saved = localStorage.getItem('gatus:collapsed-groups')
      if (saved) setCollapsedGroups(new Set(JSON.parse(saved)))
    } catch { /* ignore */ }
  }, [])

  const fetchData = useCallback(async () => {
    const isInitial = endpoints.length === 0 && suites.length === 0
    if (isInitial) setLoading(true)
    try {
      const [endpointData, suiteData] = await Promise.allSettled([
        fetchEndpointStatuses(1, RESULT_PAGE_SIZE),
        fetchSuiteStatuses(1, RESULT_PAGE_SIZE),
      ])
      if (endpointData.status === 'fulfilled') setEndpoints(endpointData.value)
      if (suiteData.status === 'fulfilled') setSuites(suiteData.value ?? [])
    } catch (err) {
      console.error('[Dashboard] fetch error:', err)
    } finally {
      if (isInitial) setLoading(false)
    }
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  useEffect(() => {
    fetchData()
  }, [fetchData])

  const refreshData = useCallback(() => {
    setEndpoints([])
    setSuites([])
    fetchData()
  }, [fetchData])

  const totalCount = endpoints.length + suites.length
  const totalHealthy = useMemo(() => {
    let ok = 0
    for (const ep of endpoints) {
      if (!ep.results?.length || ep.results[ep.results.length - 1].success) ok++
    }
    for (const s of suites) {
      if (!s.results?.length || s.results[s.results.length - 1].success) ok++
    }
    return ok
  }, [endpoints, suites])
  const totalFailing = totalCount - totalHealthy

  const filteredEndpoints = useMemo(() => {
    let filtered = [...endpoints]
    if (searchQuery) {
      const q = searchQuery.toLowerCase()
      filtered = filtered.filter(
        (e) =>
          e.name.toLowerCase().includes(q) ||
          (e.group && e.group.toLowerCase().includes(q)),
      )
    }
    if (filter === 'failing') {
      filtered = filtered.filter((e) => {
        if (!e.results?.length) return false
        return !e.results[e.results.length - 1].success
      })
    } else if (filter === 'unstable') {
      filtered = filtered.filter((e) => {
        if (!e.results?.length) return false
        return e.results.some((r) => !r.success)
      })
    }
    if (sortBy === 'health') {
      filtered.sort((a, b) => {
        const aOk = a.results?.length ? a.results[a.results.length - 1].success : true
        const bOk = b.results?.length ? b.results[b.results.length - 1].success : true
        if (!aOk && bOk) return -1
        if (aOk && !bOk) return 1
        return a.name.localeCompare(b.name)
      })
    }
    return filtered
  }, [endpoints, searchQuery, filter, sortBy])

  const filteredSuites = useMemo(() => {
    let filtered = [...suites]
    if (searchQuery) {
      const q = searchQuery.toLowerCase()
      filtered = filtered.filter(
        (s) =>
          s.name.toLowerCase().includes(q) ||
          (s.group && s.group.toLowerCase().includes(q)),
      )
    }
    if (filter === 'failing') {
      filtered = filtered.filter((s) => {
        if (!s.results?.length) return false
        return !s.results[s.results.length - 1].success
      })
    } else if (filter === 'unstable') {
      filtered = filtered.filter((s) => {
        if (!s.results?.length) return false
        return s.results.some((r) => !r.success)
      })
    }
    if (sortBy === 'health') {
      filtered.sort((a, b) => {
        const aOk = a.results?.length ? a.results[a.results.length - 1].success : true
        const bOk = b.results?.length ? b.results[b.results.length - 1].success : true
        if (!aOk && bOk) return -1
        if (aOk && !bOk) return 1
        return a.name.localeCompare(b.name)
      })
    }
    return filtered
  }, [suites, searchQuery, filter, sortBy])

  const isGrouped = sortBy === 'group'

  const combinedGroups = useMemo(() => {
    if (!isGrouped) return null
    const groups: Record<string, { endpoints: EndpointStatus[]; suites: SuiteStatus[] }> = {}
    for (const ep of filteredEndpoints) {
      const g = ep.group || 'No Group'
      if (!groups[g]) groups[g] = { endpoints: [], suites: [] }
      groups[g].endpoints.push(ep)
    }
    for (const s of filteredSuites) {
      const g = s.group || 'No Group'
      if (!groups[g]) groups[g] = { endpoints: [], suites: [] }
      groups[g].suites.push(s)
    }
    const sorted = Object.keys(groups).sort((a, b) => {
      if (a === 'No Group') return 1
      if (b === 'No Group') return -1
      return a.localeCompare(b)
    })
    const result: [string, { endpoints: EndpointStatus[]; suites: SuiteStatus[] }][] = []
    for (const key of sorted) result.push([key, groups[key]])
    return result
  }, [isGrouped, filteredEndpoints, filteredSuites])

  const activeAnnouncements = useMemo(
    () => (announcements ?? []).filter((a) => !a.archived),
    [announcements],
  )
  const archivedAnnouncements = useMemo(
    () => (announcements ?? []).filter((a) => a.archived),
    [announcements],
  )

  const handleTooltip = useCallback(
    (result: EndpointResult | null, anchor: HTMLElement | null, action: 'hover' | 'click') => {
      if (action === 'click') {
        if (!result) {
          setTooltipResult(null)
          setTooltipAnchor(null)
          setTooltipPersistent(false)
        } else {
          setTooltipResult(result)
          setTooltipAnchor(anchor)
          setTooltipPersistent(true)
        }
      } else {
        if (!tooltipPersistent) {
          setTooltipResult(result)
          setTooltipAnchor(anchor)
        }
      }
    },
    [tooltipPersistent],
  )

  const dismissTooltip = useCallback(() => {
    setTooltipResult(null)
    setTooltipAnchor(null)
    setTooltipPersistent(false)
    window.dispatchEvent(new CustomEvent('clear-data-point-selection'))
  }, [])

  const toggleGroup = useCallback((group: string) => {
    setCollapsedGroups((prev) => {
      const next = new Set(prev)
      if (next.has(group)) next.delete(group)
      else next.add(group)
      localStorage.setItem('gatus:collapsed-groups', JSON.stringify([...next]))
      return next
    })
  }, [])

  const allExpanded = useMemo(() => {
    if (!combinedGroups || combinedGroups.length === 0) return true
    return combinedGroups.every(([g]) => !collapsedGroups.has(g))
  }, [combinedGroups, collapsedGroups])

  const toggleAllGroups = useCallback(() => {
    if (!combinedGroups) return
    const next = allExpanded ? new Set(combinedGroups.map(([g]) => g)) : new Set<string>()
    setCollapsedGroups(next)
    localStorage.setItem('gatus:collapsed-groups', JSON.stringify([...next]))
  }, [combinedGroups, allExpanded])

  const toggleResponseTimeDisplay = () => {
    setShowAvgResponseTime((prev) => {
      const next = !prev
      localStorage.setItem('gatus:show-average-response-time', next ? 'true' : 'false')
      return next
    })
  }

  const unhealthyCount = (eps: EndpointStatus[]) =>
    eps.filter((e) => e.results?.length && !e.results[e.results.length - 1].success).length

  const failingSuitesCount = (ss: SuiteStatus[]) =>
    ss.filter((s) => s.results?.length && !s.results[s.results.length - 1].success).length

  return (
    <div className="relative flex min-h-screen flex-col bg-background text-foreground">
      <Header />
      <main className="relative flex-1">
        <div className="container mx-auto max-w-7xl px-4 py-6 sm:px-6">
          {/* Overall Status Summary */}
          {!loading && totalCount > 0 && (
            <Card bordered padded={false} className="mb-5 flex flex-wrap items-center justify-between gap-3 px-5 py-4">
              <div className="flex items-center gap-3">
                <span
                  className={`h-2.5 w-2.5 rounded-full ${
                    totalFailing === 0 ? 'bg-emerald-500' : 'bg-red-500'
                  }`}
                />
                <span className="text-sm font-semibold tracking-tight text-foreground sm:text-[15px]">
                  {totalFailing === 0
                    ? 'All Systems Operational'
                    : `${totalFailing} ${totalFailing === 1 ? 'Service' : 'Services'} Experiencing Issues`}
                </span>
              </div>
              <span className="rounded-full border border-border bg-muted/60 px-3 py-1 font-mono text-xs text-muted-foreground">
                {totalHealthy}/{totalCount} operational
              </span>
            </Card>
          )}

          <div className="mb-5">
            <AnnouncementBanner announcements={activeAnnouncements} />
            <SearchBar
              onSearch={setSearchQuery}
              onFilterChange={setFilter}
              onSortChange={setSortBy}
              actions={
                <>
                  {isGrouped && combinedGroups && combinedGroups.length > 1 && (
                    <Button
                      size="$3"
                      onPress={toggleAllGroups}
                      title={allExpanded ? 'Collapse all groups' : 'Expand all groups'}
                    >
                      <ChevronsUpDown className="h-3.5 w-3.5 text-muted-foreground" />
                      <span className="hidden sm:inline">{allExpanded ? 'Collapse' : 'Expand'}</span>
                    </Button>
                  )}
                  <Button
                    size="$3"
                    onPress={toggleResponseTimeDisplay}
                    title={showAvgResponseTime ? 'Show min-max response time' : 'Show average response time'}
                    className="w-9 px-0"
                  >
                    {showAvgResponseTime ? (
                      <Activity className="h-3.5 w-3.5 text-muted-foreground" />
                    ) : (
                      <Timer className="h-3.5 w-3.5 text-muted-foreground" />
                    )}
                  </Button>
                  <Button
                    size="$3"
                    onPress={refreshData}
                    title="Refresh data"
                    className="w-9 px-0"
                  >
                    <RefreshCw className="h-3.5 w-3.5 text-muted-foreground" />
                  </Button>
                </>
              }
            />
          </div>

          {loading && (
            <div className="flex items-center justify-center py-20">
              <Loading size="lg" />
            </div>
          )}

          {!loading && filteredEndpoints.length === 0 && filteredSuites.length === 0 && (
            <div className="py-20 text-center">
              <AlertCircle className="mx-auto mb-4 h-10 w-10 text-muted-foreground/60" />
              <h3 className="mb-1.5 text-base font-semibold">No endpoints or suites found</h3>
              <p className="text-sm text-muted-foreground">
                {searchQuery || filter !== 'none'
                  ? 'Try adjusting your filters'
                  : 'No endpoints or suites are configured'}
              </p>
            </div>
          )}

          {!loading && (filteredEndpoints.length > 0 || filteredSuites.length > 0) && (
            <>
              {isGrouped && combinedGroups ? (
                <div className="space-y-3">
                  {combinedGroups.map(([group, items]) => {
                    const isOpen = !collapsedGroups.has(group)
                    const groupTotal = items.endpoints.length + items.suites.length
                    const groupFailing = unhealthyCount(items.endpoints) + failingSuitesCount(items.suites)
                    const groupHealthy = groupTotal - groupFailing

                    return (
                      <Card key={group} bordered padded={false} className="overflow-hidden">
                        <button
                          type="button"
                          onClick={() => toggleGroup(group)}
                          className={`flex w-full cursor-pointer items-center justify-between px-4 py-3 text-left transition-colors hover:bg-accent/40 sm:px-5 ${
                            isOpen ? 'border-b border-border' : ''
                          }`}
                        >
                          <div className="flex items-center gap-2.5">
                            {isOpen ? (
                              <ChevronDown className="h-4 w-4 text-muted-foreground" />
                            ) : (
                              <ChevronRight className="h-4 w-4 text-muted-foreground" />
                            )}
                            <h2 className="text-sm font-semibold tracking-tight text-foreground sm:text-[15px]">
                              {group}
                            </h2>
                          </div>
                          <div className="flex items-center gap-2.5">
                            <span className="font-mono text-xs text-muted-foreground">
                              {groupHealthy}/{groupTotal}
                            </span>
                            {groupFailing > 0 ? (
                              <span className="rounded-full bg-red-500/15 px-2 py-0.5 font-mono text-[11px] font-medium text-red-500 border border-red-500/25">
                                {groupFailing} down
                              </span>
                            ) : (
                              <CheckCircle2 className="h-4 w-4 text-emerald-500" />
                            )}
                          </div>
                        </button>

                        {isOpen && (
                          <div className="p-4">
                            {items.suites.length > 0 && (
                              <div className="mb-4">
                                <h3 className="mb-2.5 text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">
                                  Suites
                                </h3>
                                <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
                                  {items.suites.map((s) => (
                                    <SuiteCard
                                      key={s.key}
                                      suite={s}
                                      maxResults={RESULT_PAGE_SIZE}
                                      onNavigate={(k) => navigate(`/suites/${k}`)}
                                      onTooltip={handleTooltip}
                                    />
                                  ))}
                                </div>
                              </div>
                            )}
                            {items.endpoints.length > 0 && (
                              <div>
                                {items.suites.length > 0 && (
                                  <h3 className="mb-2.5 text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">
                                    Endpoints
                                  </h3>
                                )}
                                <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
                                  {items.endpoints.map((ep) => (
                                    <EndpointCard
                                      key={ep.key}
                                      endpoint={ep}
                                      maxResults={RESULT_PAGE_SIZE}
                                      showAverageResponseTime={showAvgResponseTime}
                                      onNavigate={(k) => navigate(`/endpoints/${k}`)}
                                      onTooltip={handleTooltip}
                                    />
                                  ))}
                                </div>
                              </div>
                            )}
                          </div>
                        )}
                      </Card>
                    )
                  })}
                </div>
              ) : (
                <div>
                  {filteredSuites.length > 0 && (
                    <div className="mb-6">
                      <h2 className="mb-3 text-base font-semibold">Suites</h2>
                      <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
                        {filteredSuites.map((s) => (
                          <SuiteCard
                            key={s.key}
                            suite={s}
                            maxResults={RESULT_PAGE_SIZE}
                            onNavigate={(k) => navigate(`/suites/${k}`)}
                            onTooltip={handleTooltip}
                          />
                        ))}
                      </div>
                    </div>
                  )}
                  {filteredEndpoints.length > 0 && (
                    <div>
                      {filteredSuites.length > 0 && <h2 className="mb-3 text-base font-semibold">Endpoints</h2>}
                      <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
                        {filteredEndpoints.map((ep) => (
                          <EndpointCard
                            key={ep.key}
                            endpoint={ep}
                            maxResults={RESULT_PAGE_SIZE}
                            showAverageResponseTime={showAvgResponseTime}
                            onNavigate={(k) => navigate(`/endpoints/${k}`)}
                            onTooltip={handleTooltip}
                          />
                        ))}
                      </div>
                    </div>
                  )}
                </div>
              )}
            </>
          )}

          {archivedAnnouncements.length > 0 && (
            <div className="mt-12 pb-8">
              <PastAnnouncements announcements={archivedAnnouncements} />
            </div>
          )}
        </div>
      </main>
      <Footer />
      <Settings onRefresh={fetchData} />
      <Tooltip result={tooltipResult} anchor={tooltipAnchor} persistent={tooltipPersistent} onDismiss={dismissTooltip} />
    </div>
  )
}
