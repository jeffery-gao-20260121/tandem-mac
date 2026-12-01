<script setup lang="ts" generic="T extends RowData">
import type { ColumnDef, RowData, SortingState } from '@tanstack/vue-table'
import type { Features } from './columns'
import { ArrowDown, ArrowUp, ChevronLeft, ChevronRight, ChevronsUpDown } from '@lucide/vue'
import { Button } from '@tandem/shadcn/components/button'
import { Table, TableBody, TableCell, TableEmpty, TableHead, TableHeader, TableRow } from '@tandem/shadcn/components/table'
import { FlexRender, useTable } from '@tanstack/vue-table'
import { computed, toRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { features } from './columns'

const props = withDefaults(
  defineProps<{
    columns: ColumnDef<Features, T, any>[]
    data: T[]
    search?: string
    sort?: SortingState
    size?: number
    sortable?: boolean
    children?: (row: T) => T[] | undefined
    onOpen?: (row: T) => void
  }>(),
  { search: '', sort: () => [], size: 50, sortable: true, children: undefined, onOpen: undefined },
)

const { t, n } = useI18n()

const table = useTable({
  features,
  columns: props.columns,
  data: toRef(props, 'data'),
  getSubRows: props.children,
  globalFilterFn: 'includesString',
  enableSorting: props.sortable,
  initialState: { sorting: props.sort, pagination: { pageIndex: 0, pageSize: props.size }, expanded: true },
})

watch(() => props.search, (value) => table.setGlobalFilter(value), { immediate: true })

const pagination = computed(() => table.atoms.pagination.get())
const total = computed(() => table.getFilteredRowModel().rows.length)

const align = (value: 'start' | 'end' | undefined) => (value === 'end' ? 'text-right tabular-nums' : '')

function order(sorted: false | 'asc' | 'desc') {
  if (sorted === 'asc') return 'ascending'
  if (sorted === 'desc') return 'descending'
  return undefined
}
</script>

<template>
  <div class="space-y-3 bg-card">
    <div class="overflow-x-auto">
      <Table>
        <TableHeader>
          <TableRow v-for="group in table.getHeaderGroups()" :key="group.id" class="bg-muted/60 hover:bg-muted/60">
            <TableHead
              v-for="header in group.headers"
              :key="header.id"
              :class="[align(header.column.columnDef.meta?.align), 'h-9 text-xs font-normal text-muted-foreground first:pl-5 last:pr-5']"
              :aria-sort="order(header.column.getIsSorted())"
            >
              <button
                v-if="!header.isPlaceholder && header.column.getCanSort()"
                type="button"
                class="inline-flex items-center gap-1 rounded-sm hover:text-foreground"
                @click="header.column.getToggleSortingHandler()?.($event)"
              >
                <FlexRender :header="header" />
                <ArrowUp v-if="header.column.getIsSorted() === 'asc'" class="size-3.5" aria-hidden="true" />
                <ArrowDown v-else-if="header.column.getIsSorted() === 'desc'" class="size-3.5" aria-hidden="true" />
                <ChevronsUpDown v-else class="size-3.5 opacity-40" aria-hidden="true" />
              </button>
              <FlexRender v-else-if="!header.isPlaceholder" :header="header" />
            </TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <template v-if="table.getRowModel().rows.length">
            <TableRow
              v-for="row in table.getRowModel().rows"
              :key="row.id"
              :class="onOpen && 'cursor-pointer outline-none focus-visible:bg-muted/50'"
              :tabindex="onOpen ? 0 : undefined"
              @click="onOpen?.(row.original)"
              @keydown.enter="onOpen?.(row.original)"
            >
              <TableCell v-for="(cell, index) in row.getAllCells()" :key="cell.id" :class="[align(cell.column.columnDef.meta?.align), { 'text-muted-foreground': cell.column.columnDef.meta?.muted }, 'h-10 first:pl-5 last:pr-5']">
                <div v-if="children && !index" class="flex items-center gap-1.5" :style="{ paddingLeft: `${row.depth * 1.5}rem` }">
                  <button
                    v-if="row.getCanExpand()"
                    type="button"
                    class="-ml-1 grid size-6 shrink-0 place-items-center rounded-md text-muted-foreground outline-none hover:bg-muted hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring/50"
                    :aria-expanded="row.getIsExpanded()"
                    :aria-label="t(row.getIsExpanded() ? 'ui.collapse' : 'ui.expand')"
                    @click.stop="row.toggleExpanded()"
                    @keydown.enter.stop
                  >
                    <ChevronRight class="size-4 transition-transform" :class="{ 'rotate-90': row.getIsExpanded() }" aria-hidden="true" />
                  </button>
                  <span v-else class="-ml-1 size-6 shrink-0" aria-hidden="true" />
                  <FlexRender :cell="cell" />
                </div>
                <FlexRender v-else :cell="cell" />
              </TableCell>
            </TableRow>
          </template>
          <TableEmpty v-else :colspan="table.getAllLeafColumns().length">
            <slot name="empty">
              {{ t('ui.empty') }}
            </slot>
          </TableEmpty>
        </TableBody>
      </Table>
    </div>
    <div v-if="table.getPageCount() > 1" class="flex items-center justify-between px-5 pb-4 text-xs text-muted-foreground">
      <span>{{ t('ui.page', { total: n(total, 'integer'), page: pagination.pageIndex + 1, pages: table.getPageCount() }) }}</span>
      <div class="flex gap-2">
        <Button variant="outline" size="sm" :disabled="!table.getCanPreviousPage()" @click="table.previousPage()">
          <ChevronLeft aria-hidden="true" />{{ t('ui.previous') }}
        </Button>
        <Button variant="outline" size="sm" :disabled="!table.getCanNextPage()" @click="table.nextPage()">
          {{ t('ui.next') }}<ChevronRight aria-hidden="true" />
        </Button>
      </div>
    </div>
  </div>
</template>
