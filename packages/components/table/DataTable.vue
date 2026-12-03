<script setup lang="ts" generic="T extends RowData">
import type { ColumnDef, RowData, SortingState } from '@tanstack/vue-table'
import type { Features } from './columns'
import { ArrowDown, ArrowUp, ChevronsUpDown } from '@lucide/vue'
import { Table, TableBody, TableCell, TableEmpty, TableHead, TableHeader, TableRow } from '@tandem/shadcn/components/table'
import { FlexRender, useTable } from '@tanstack/vue-table'
import { computed, toRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { features } from './columns'
import { pageSize } from './pages'
import Pager from './Pager.vue'

const props = withDefaults(
  defineProps<{
    columns: ColumnDef<Features, T, any>[]
    data: T[]
    search?: string
    sort?: SortingState
    size?: number
    sortable?: boolean
    onOpen?: (row: T) => void
  }>(),
  { search: '', sort: () => [], size: pageSize, sortable: true, onOpen: undefined },
)

const { t } = useI18n()

const table = useTable({
  features,
  columns: props.columns,
  data: toRef(props, 'data'),
  globalFilterFn: 'includesString',
  enableSorting: props.sortable,
  initialState: { sorting: props.sort, pagination: { pageIndex: 0, pageSize: props.size } },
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
  <div class="bg-card">
    <div class="overflow-x-auto">
      <Table>
        <TableHeader>
          <TableRow v-for="group in table.getHeaderGroups()" :key="group.id" class="bg-muted/60 hover:bg-muted/60">
            <TableHead
              v-for="header in group.headers"
              :key="header.id"
              :class="[align(header.column.columnDef.meta?.align), header.column.columnDef.meta?.class, 'h-9 text-xs font-normal text-muted-foreground first:pl-5 last:pr-5']"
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
              <TableCell
                v-for="cell in row.getAllCells()"
                :key="cell.id"
                :class="[align(cell.column.columnDef.meta?.align), cell.column.columnDef.meta?.class, { 'text-muted-foreground': cell.column.columnDef.meta?.muted }, 'h-10 first:pl-5 last:pr-5']"
              >
                <FlexRender :cell="cell" />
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
    <Pager :page="pagination.pageIndex + 1" :total="total" :size="pagination.pageSize" @update:page="(page) => table.setPageIndex(page - 1)" />
  </div>
</template>
