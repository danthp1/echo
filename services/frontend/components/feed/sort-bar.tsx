'use client'

import { useRouter, usePathname, useSearchParams } from 'next/navigation'
import { Suspense } from 'react'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'

type SortMode = 'hot' | 'new' | 'top'
type TopRange = 'day' | 'week' | 'month' | 'year' | 'all'

interface SortBarProps {
  currentSort?: SortMode
  currentRange?: TopRange
}

function SortBarInner({ currentSort = 'hot', currentRange = 'week' }: SortBarProps) {
  const router = useRouter()
  const pathname = usePathname()
  const searchParams = useSearchParams()

  const updateSort = (sort: SortMode) => {
    const params = new URLSearchParams(searchParams.toString())
    params.set('sort', sort)
    if (sort !== 'top') {
      params.delete('range')
    }
    router.push(`${pathname}?${params.toString()}`)
  }

  const updateRange = (range: TopRange) => {
    const params = new URLSearchParams(searchParams.toString())
    params.set('sort', 'top')
    params.set('range', range)
    router.push(`${pathname}?${params.toString()}`)
  }

  return (
    <div className="flex items-center gap-3 flex-wrap">
      <Tabs
        value={currentSort}
        onValueChange={(v) => updateSort(v as SortMode)}
      >
        <TabsList className="bg-transparent border border-border h-9 p-0 gap-0">
          <TabsTrigger
            value="hot"
            className="px-4 h-9 rounded-none border-b-2 border-transparent data-[state=active]:border-accent data-[state=active]:text-accent data-[state=active]:bg-transparent data-[state=active]:shadow-none"
          >
            Hot
          </TabsTrigger>
          <TabsTrigger
            value="new"
            className="px-4 h-9 rounded-none border-b-2 border-transparent data-[state=active]:border-accent data-[state=active]:text-accent data-[state=active]:bg-transparent data-[state=active]:shadow-none"
          >
            New
          </TabsTrigger>
          <TabsTrigger
            value="top"
            className="px-4 h-9 rounded-none border-b-2 border-transparent data-[state=active]:border-accent data-[state=active]:text-accent data-[state=active]:bg-transparent data-[state=active]:shadow-none"
          >
            Top
          </TabsTrigger>
        </TabsList>
      </Tabs>

      {currentSort === 'top' && (
        <Select
          value={currentRange}
          onValueChange={(v) => updateRange(v as TopRange)}
        >
          <SelectTrigger className="w-28 h-9">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="day">Today</SelectItem>
            <SelectItem value="week">This Week</SelectItem>
            <SelectItem value="month">This Month</SelectItem>
            <SelectItem value="year">This Year</SelectItem>
            <SelectItem value="all">All Time</SelectItem>
          </SelectContent>
        </Select>
      )}
    </div>
  )
}

/**
 * Sort bar for community feed — Hot | New | Top (with time filter for Top).
 * Updates URL searchParams on change.
 */
export function SortBar(props: SortBarProps) {
  return (
    <Suspense fallback={<div className="h-9" />}>
      <SortBarInner {...props} />
    </Suspense>
  )
}
