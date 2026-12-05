import { useState, useEffect, useMemo, useCallback } from 'react'
import { Button, Card } from '@/components/ui'
import {
  Activity,
  Timer,
  RefreshCw,
  AlertCircle,
  AlertTriangle,
  ChevronDown,
  ChevronRight,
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

const GROUP_ORDER = [
  'Core API',
  'AI',
  'Identity & Security',
  'Commerce',
  'Data',
  'Platform',
  'Observe',
  'Web',
]

function compareGroups(a: string, b: string): number {
  if (a === 'No Group') return 1
  if (b === 'No Group') return -1
  const ia = GROUP_ORDER.indexOf(a)
  const ib = GROUP_ORDER.indexOf(b)
  if (ia !== -1 && ib !== -1) return ia - ib
  if (ia !== -1) return -1
  if (ib !== -1) return 1
  return a.localeCompare(b)
}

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
  const [sortBy, setSortBy] = useState('name')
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
    const sorted = Object.keys(groups).sort(compareGroups)
    const result: [string, { endpoints: EndpointStatus[]; suites: SuiteStatus[] }][] = []
    for (const key of sorted) result.push([key, groups[key]])
    return result
  }, [isGrouped, filteredEndpoints, filteredSuites])

  const summary = useMemo(() => {
    const total = endpoints.length + suites.length
    let operational = 0
    let failing = 0
    let pending = 0
    let totalChecks = 0
    let okChecks = 0
    let latencySum = 0
    let latencyCount = 0

    for (const ep of endpoints) {
      const results = ep.results ?? []
      if (results.length === 0) {
        pending++
        continue
      }
      const latest = results[results.length - 1]
      if (latest.success) operational++
      else failing++
      for (const r of results) {
        totalChecks++
        if (r.success) okChecks++
        if (r.duration) {
          latencySum += r.duration / 1_000_000
          latencyCount++
        }
      }
    }
    for (const s of suites) {
      const results = s.results ?? []
      if (results.length === 0) {
        pending++
        continue
      }
      if (results[results.length - 1].success) operational++
      else failing++
    }

    const uptimePct = totalChecks > 0 ? ((okChecks / totalChecks) * 100).toFixed(2) : null
    const avgMs = latencyCount > 0 ? Math.round(latencySum / latencyCount) : null
    return { total, operational, failing, pending, uptimePct, avgMs }
  }, [endpoints, suites])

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
    <div className="relative flex min-h-screen flex-col">
      <Header />
      <main className="relative flex-1">
        <div className="container mx-auto max-w-7xl px-4 py-6">
          <div className="mb-6 space-y-4">
            {summary.total > 0 && (
              <Card
                bordered
                padded={false}
                className={`flex flex-col justify-between gap-4 px-5 py-4 sm:flex-row sm:items-center ${
                  summary.failing === 0
                    ? 'border-emerald-500/25 bg-emerald-500/[0.06]'
                    : summary.failing < summary.total / 2
                      ? 'border-amber-500/30 bg-amber-500/[0.07]'
                      : 'border-red-500/30 bg-red-500/[0.07]'
                }`}
              >
                <div className="flex items-center gap-3.5">
                  {summary.failing === 0 ? (
                    <span className="relative flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-emerald-500/15 text-emerald-500">
                      <CheckCircle2 className="h-5 w-5" />
                    </span>
                  ) : summary.failing < summary.total / 2 ? (
                    <span className="relative flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-amber-500/15 text-amber-500">
                      <AlertTriangle className="h-5 w-5" />
                    </span>
                  ) : (
                    <span className="relative flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-red-500/15 text-red-500">
                      <AlertCircle className="h-5 w-5" />
                    </span>
                  )}
                  <div>
                    <h1 className="text-base font-semibold tracking-tight text-foreground sm:text-lg">
                      {summary.failing === 0
                        ? 'All Systems Operational'
                        : summary.failing === 1
                          ? '1 Service Degraded'
                          : `${summary.failing} Services Degraded`}
                    </h1>
                    <p className="text-xs text-muted-foreground sm:text-[13px]">
                      {summary.operational} of {summary.total} services operational
                      {summary.uptimePct ? ` · ${summary.uptimePct}% uptime` : ''}
                      {summary.avgMs !== null ? ` · ~${summary.avgMs}ms avg` : ''}
                    </p>
                  </div>
                </div>
                <div className="flex items-center gap-1 self-end sm:self-center">
                  <Button
                    chromeless
                    circular
                    size="$3"
                    onPress={toggleResponseTimeDisplay}
                    aria-label={showAvgResponseTime ? 'Show min-max response time' : 'Show average response time'}
                    title={showAvgResponseTime ? 'Show min-max response time' : 'Show average response time'}
                  >
                    {showAvgResponseTime ? <Activity className="h-4 w-4 text-muted-foreground" /> : <Timer className="h-4 w-4 text-muted-foreground" />}
                  </Button>
                  <Button
                    chromeless
                    circular
                    size="$3"
                    onPress={refreshData}
                    aria-label="Refresh status data"
                    title="Refresh data"
                  >
                    <RefreshCw className="h-4 w-4 text-muted-foreground" />
                  </Button>
                </div>
              </Card>
            )}

            {summary.total === 0 && (
              <div className="flex items-center justify-end gap-1">
                <Button
                  chromeless
                  circular
                  size="$3"
                  onPress={toggleResponseTimeDisplay}
                  aria-label={showAvgResponseTime ? 'Show min-max response time' : 'Show average response time'}
                  title={showAvgResponseTime ? 'Show min-max response time' : 'Show average response time'}
                >
                  {showAvgResponseTime ? <Activity className="h-4 w-4" /> : <Timer className="h-4 w-4" />}
                </Button>
                <Button
                  chromeless
                  circular
                  size="$3"
                  onPress={refreshData}
                  aria-label="Refresh status data"
                  title="Refresh data"
                >
                  <RefreshCw className="h-4 w-4" />
                </Button>
              </div>
            )}

            <AnnouncementBanner announcements={activeAnnouncements} />
            <SearchBar onSearch={setSearchQuery} onFilterChange={setFilter} onSortChange={setSortBy} />
          </div>

          {loading && (
            <div className="flex items-center justify-center py-20">
              <Loading size="lg" />
            </div>
          )}

          {!loading && filteredEndpoints.length === 0 && filteredSuites.length === 0 && (
            <div className="py-20 text-center">
              <AlertCircle className="mx-auto mb-4 h-12 w-12 text-muted-foreground" />
              <h3 className="mb-2 text-lg font-semibold">No endpoints or suites found</h3>
              <p className="text-muted-foreground">
                {searchQuery || filter !== 'none'
                  ? 'Try adjusting your filters'
                  : 'No endpoints or suites are configured'}
              </p>
            </div>
          )}

          {!loading && (filteredEndpoints.length > 0 || filteredSuites.length > 0) && (
            <>
              {isGrouped && combinedGroups ? (
                <div className="space-y-4">
                  {combinedGroups.map(([group, items]) => {
                    const isExpanded = !collapsedGroups.has(group)
                    const groupTotal = items.endpoints.length + items.suites.length
                    const groupFailing = unhealthyCount(items.endpoints) + failingSuitesCount(items.suites)
                    return (
                    <Card key={group} bordered padded={false} className="overflow-hidden">
                      <Button
                        chromeless
                        onPress={() => toggleGroup(group)}
                        aria-expanded={isExpanded}
                        className={`flex w-full items-center justify-between px-5 py-3.5 hover:bg-accent/40 ${isExpanded ? 'border-b border-border' : ''}`}
                      >
                        <div className="flex items-center gap-2.5">
                          {isExpanded ? (
                            <ChevronDown className="h-4 w-4 text-muted-foreground" />
                          ) : (
                            <ChevronRight className="h-4 w-4 text-muted-foreground" />
                          )}
                          <h2 className="text-[15px] font-semibold tracking-tight">{group}</h2>
                          <span className="font-mono text-xs text-muted-foreground">
                            {groupTotal}
                          </span>
                        </div>
                        <div className="flex items-center gap-2">
                          {groupFailing > 0 ? (
                            <span className="rounded-full bg-red-500/90 px-2.5 py-0.5 text-xs font-medium text-white">
                              {groupFailing} degraded
                            </span>
                          ) : (
                            <span className="inline-flex items-center gap-1.5 text-xs font-medium text-emerald-500">
                              <CheckCircle2 className="h-4 w-4" />
                              <span className="hidden sm:inline">Operational</span>
                            </span>
                          )}
                        </div>
                      </Button>

                      {isExpanded && (
                        <div className="p-4">
                          {items.suites.length > 0 && (
                            <div className="mb-4">
                              <h3 className="mb-3 text-xs font-semibold uppercase tracking-wider text-muted-foreground/70">Suites</h3>
                              <div className="grid gap-3 grid-cols-1 sm:grid-cols-2 lg:grid-cols-3">
                                {items.suites.map((s) => (
                                  <SuiteCard key={s.key} suite={s} maxResults={RESULT_PAGE_SIZE} onNavigate={(k) => navigate(`/suites/${k}`)} onTooltip={handleTooltip} />
                                ))}
                              </div>
                            </div>
                          )}
                          {items.endpoints.length > 0 && (
                            <div>
                              {items.suites.length > 0 && (
                                <h3 className="mb-3 text-xs font-semibold uppercase tracking-wider text-muted-foreground/70">Endpoints</h3>
                              )}
                              <div className="grid gap-3 grid-cols-1 sm:grid-cols-2 lg:grid-cols-3">
                                {items.endpoints.map((ep) => (
                                  <EndpointCard key={ep.key} endpoint={ep} maxResults={RESULT_PAGE_SIZE} showAverageResponseTime={showAvgResponseTime} onNavigate={(k) => navigate(`/endpoints/${k}`)} onTooltip={handleTooltip} />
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
                      <h2 className="mb-3 text-lg font-semibold">Suites</h2>
                      <div className="grid gap-3 grid-cols-1 sm:grid-cols-2 lg:grid-cols-3">
                        {filteredSuites.map((s) => (
                          <SuiteCard key={s.key} suite={s} maxResults={RESULT_PAGE_SIZE} onNavigate={(k) => navigate(`/suites/${k}`)} onTooltip={handleTooltip} />
                        ))}
                      </div>
                    </div>
                  )}
                  {filteredEndpoints.length > 0 && (
                    <div>
                      {filteredSuites.length > 0 && <h2 className="mb-3 text-lg font-semibold">Endpoints</h2>}
                      <div className="grid gap-3 grid-cols-1 sm:grid-cols-2 lg:grid-cols-3">
                        {filteredEndpoints.map((ep) => (
                          <EndpointCard key={ep.key} endpoint={ep} maxResults={RESULT_PAGE_SIZE} showAverageResponseTime={showAvgResponseTime} onNavigate={(k) => navigate(`/endpoints/${k}`)} onTooltip={handleTooltip} />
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
