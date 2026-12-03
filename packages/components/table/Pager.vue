<script setup lang="ts">
import { ChevronLeft, ChevronRight } from '@lucide/vue'
import { Pagination, PaginationContent, PaginationNext, PaginationPrevious } from '@tandem/shadcn/components/pagination'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

const props = defineProps<{ total: number; size: number }>()

const page = defineModel<number>('page', { required: true })

const { t, n } = useI18n()

const pages = computed(() => Math.ceil(props.total / props.size))
</script>

<template>
  <Pagination v-if="pages > 1" v-model:page="page" :total="total" :items-per-page="size" class="justify-between gap-4 px-5 py-3 text-xs text-muted-foreground">
    <span>{{ t('ui.page', { total: n(total, 'integer'), page, pages }) }}</span>
    <PaginationContent>
      <PaginationPrevious size="sm">
        <ChevronLeft aria-hidden="true" />{{ t('ui.previous') }}
      </PaginationPrevious>
      <PaginationNext size="sm">
        {{ t('ui.next') }}<ChevronRight aria-hidden="true" />
      </PaginationNext>
    </PaginationContent>
  </Pagination>
</template>
