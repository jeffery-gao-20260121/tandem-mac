<script setup lang="ts">
import { Command, PanelLeftClose, Plug, Search } from '@lucide/vue'
import type { Tone } from '@tandem/components'
import { tones } from '@tandem/components'
import { Badge } from '@tandem/shadcn/components/badge'
import { Button } from '@tandem/shadcn/components/button'
import { Kbd } from '@tandem/shadcn/components/kbd'
import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarGroup,
  SidebarGroupLabel,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuBadge,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarSeparator,
  useSidebar,
} from '@tandem/shadcn/components/sidebar'
import { Link } from '@tanstack/vue-router'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { usePlugin } from '../../../composables'
import { useActions, useArea } from './menu'
import { useNotices } from './notices'

const emit = defineEmits<{ command: [] }>()

const { t, n, d } = useI18n()
const { open, setOpen } = useSidebar()
const area = useArea()
const actions = useActions()
const notices = useNotices()
const { tokens, token, state, old } = usePlugin()

const sections = computed(() => area.value?.sections ?? [])

const badges = computed<Record<string, { count: number; tone: Tone }>>(() => ({
  'shell.pages.me.shares': { count: notices.value.unread.total, tone: 'blue' },
  'shell.pages.admin.deletions': { count: notices.value.pending.total, tone: 'red' },
  'shell.pages.admin.silence': { count: notices.value.silent.total, tone: 'red' },
}))

const row = 'h-8 gap-2.5 rounded-md px-2 text-[13px] text-foreground/80 [&>svg]:text-foreground/60'
const item = `${row} data-[status=active]:bg-primary/8 data-[status=active]:font-medium data-[status=active]:text-foreground data-[status=active]:[&>svg]:text-primary`
const badge = 'top-1.5 right-2 h-5 rounded-full px-1.5 text-[11px] font-medium'
const heading = 'h-6 px-2 text-[11px] font-medium tracking-wider text-muted-foreground uppercase'
</script>

<template>
  <Sidebar v-if="open" collapsible="none" class="w-60 shrink-0 border-r">
    <SidebarHeader class="px-3 pt-3.5 pb-1">
      <div class="flex items-center justify-between pl-1">
        <h2 class="truncate text-[15px] font-semibold tracking-tight">
          {{ area && t(area.label) }}
        </h2>
        <div class="flex items-center text-foreground/60">
          <Button variant="ghost" size="icon-sm" class="size-7" :aria-label="t('shell.command')" @click="emit('command')">
            <Search class="size-4" />
          </Button>
          <Button variant="ghost" size="icon-sm" class="size-7" :aria-label="t('shell.collapse')" @click="setOpen(false)">
            <PanelLeftClose class="size-4" />
          </Button>
        </div>
      </div>
    </SidebarHeader>
    <SidebarContent class="gap-0 scrollbar-none">
      <template v-for="(section, index) in sections" :key="section.label">
        <SidebarSeparator v-if="index" class="mx-4 w-auto" />
        <SidebarGroup class="px-3 py-2">
          <SidebarGroupLabel :class="heading">
            {{ t(section.label) }}
          </SidebarGroupLabel>
          <SidebarMenu class="gap-0.5">
            <SidebarMenuItem v-for="entry in section.pages" :key="entry.label">
              <SidebarMenuButton as-child :class="item">
                <Link v-bind="entry.link">
                  <component :is="entry.icon" :stroke-width="1.75" />
                  <span class="truncate">{{ entry.title }}</span>
                </Link>
              </SidebarMenuButton>
              <SidebarMenuBadge v-if="badges[entry.label]?.count" :class="[badge, tones[badges[entry.label]!.tone]]">
                {{ n(badges[entry.label]!.count, 'integer') }}
              </SidebarMenuBadge>
            </SidebarMenuItem>
          </SidebarMenu>
        </SidebarGroup>
      </template>
      <SidebarGroup class="mt-auto px-3 py-1.5">
        <SidebarGroupLabel :class="[heading, 'h-7']">
          {{ t('shell.sections.quick') }}
        </SidebarGroupLabel>
        <SidebarMenu class="gap-0.5">
          <SidebarMenuItem v-for="entry in actions" :key="entry.label">
            <SidebarMenuButton as-child :class="row">
              <Link v-bind="entry.link">
                <component :is="entry.icon" :stroke-width="1.75" />
                <span>{{ entry.title }}</span>
              </Link>
            </SidebarMenuButton>
          </SidebarMenuItem>
          <SidebarMenuItem>
            <SidebarMenuButton :class="row" @click="emit('command')">
              <Command :stroke-width="1.75" />
              <span>{{ t('shell.command') }}</span>
            </SidebarMenuButton>
            <Kbd class="pointer-events-none absolute top-1.5 right-2">
              ⌘K
            </Kbd>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarGroup>
    </SidebarContent>
    <SidebarFooter v-if="tokens" class="p-3">
      <div class="space-y-2.5 rounded-xl bg-muted p-3">
        <div class="flex items-center gap-2">
          <span class="grid size-6 shrink-0 place-items-center rounded-md bg-background shadow-xs" :class="state === 'normal' ? 'text-good' : 'text-muted-foreground'" aria-hidden="true">
            <Plug class="size-3.5" />
          </span>
          <span class="min-w-0 flex-1 truncate text-[13px] font-medium">{{ t(`reporting.${state}`) }}</span>
          <Badge v-if="token && old(token)" variant="orange">
            {{ t('plugin.upgrade') }}
          </Badge>
          <span v-else-if="token?.plugin_version" class="rounded-md border bg-background px-1.5 py-px text-[11px] font-medium tabular-nums">{{ token.plugin_version }}</span>
        </div>
        <div class="flex items-center justify-between gap-2 text-xs">
          <span class="truncate text-muted-foreground">{{ token?.seen_at ? `${t('term.seen')} · ${d(new Date(token.seen_at), 'time')}` : t('plugin.first') }}</span>
          <Link to="/me/plugin" class="shrink-0 font-medium text-primary hover:underline">
            {{ t(token ? 'shell.pages.me.plugin' : 'shell.actions.link') }}
          </Link>
        </div>
      </div>
    </SidebarFooter>
  </Sidebar>
</template>
