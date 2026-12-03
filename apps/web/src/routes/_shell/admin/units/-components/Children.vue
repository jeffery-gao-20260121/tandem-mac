<script setup lang="ts">
import type { Rollup } from './rollup'
import { ChevronRight, FolderPlus, Network } from '@lucide/vue'
import { leaf } from '@tandem/common'
import { Avatars, Meter } from '@tandem/components'
import { useFormats } from '@tandem/composables'
import { Button } from '@tandem/shadcn/components/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@tandem/shadcn/components/card'
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@tandem/shadcn/components/empty'
import { Link } from '@tanstack/vue-router'
import { useI18n } from 'vue-i18n'

defineProps<{ items: Array<Partial<Rollup> & { path: string; name: string; kind: string; members: number; children: number }>; writable: boolean }>()

const emit = defineEmits<{ create: [] }>()

const { t } = useI18n()
const formats = useFormats()
</script>

<template>
  <div v-if="items.length" class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
    <Link v-for="item in items" :key="item.path" to="/admin/units/$" :params="{ _splat: item.path }" class="group rounded-xl outline-none focus-visible:ring-3 focus-visible:ring-ring/50">
      <Card class="h-full gap-4 py-4 shadow-none transition-colors group-hover:border-primary/40">
        <CardHeader class="flex items-center gap-3 px-4">
          <span class="grid size-8 shrink-0 place-items-center rounded-lg bg-primary/10 text-primary" aria-hidden="true">
            <Network class="size-4" />
          </span>
          <span class="flex min-w-0 flex-1 flex-col gap-1">
            <CardTitle class="truncate text-sm">{{ item.name }}</CardTitle>
            <CardDescription class="flex gap-1.5 truncate text-xs">
              <span v-if="item.name !== leaf(item.path)" class="font-mono">{{ item.path }}</span>
              <span v-if="item.kind">{{ item.kind }}</span>
              <span v-if="item.children">{{ t('unit.nested', { n: formats.integer(item.children) }, item.children) }}</span>
            </CardDescription>
          </span>
          <ChevronRight class="size-4 shrink-0 text-muted-foreground transition-transform group-hover:translate-x-0.5" aria-hidden="true" />
        </CardHeader>
        <CardContent class="flex flex-wrap items-center justify-between gap-x-6 gap-y-3 px-4">
          <span class="flex items-center gap-2">
            <Avatars v-if="item.names" :names="item.names" />
            <span class="tabular-nums" :class="{ 'text-muted-foreground': !(item.names?.length ?? item.members) }">{{ t('count.members', { n: formats.integer(item.names?.length ?? item.members) }, item.names?.length ?? item.members) }}</span>
          </span>
          <span v-if="item.rate !== undefined" class="flex items-center gap-2 text-xs text-muted-foreground">
            {{ t('figure.active_rate.label') }}
            <Meter :value="item.rate" :label="t('figure.active_rate.label')" :format="formats.ratio" class="w-32 text-[13px] text-foreground" />
          </span>
        </CardContent>
      </Card>
    </Link>
  </div>
  <Empty v-else class="border bg-card">
    <EmptyHeader>
      <EmptyMedia variant="icon">
        <Network />
      </EmptyMedia>
      <EmptyTitle>{{ t('unit.leaf') }}</EmptyTitle>
      <EmptyDescription>{{ t('unit.nest') }}</EmptyDescription>
    </EmptyHeader>
    <EmptyContent v-if="writable">
      <Button size="sm" @click="emit('create')">
        <FolderPlus />
        {{ t('units.child') }}
      </Button>
    </EmptyContent>
  </Empty>
</template>
