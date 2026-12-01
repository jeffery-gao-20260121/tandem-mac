<script setup lang="ts">
import { Command, PanelLeftClose, Plug, Search } from '@lucide/vue'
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
import { actions, useArea } from './menu'

const emit = defineEmits<{ command: [] }>()

const { t, n } = useI18n()
const { open, setOpen } = useSidebar()
const area = useArea()

const sections = computed(() => [{ label: 'shell.sections.main', pages: area.value.pages }, ...area.value.groups])

const badges: Record<string, { count: number; tone: 'red' | 'blue' }> = {
  'shell.pages.shares': { count: 2, tone: 'blue' },
  'shell.pages.people': { count: 31, tone: 'blue' },
  'shell.pages.lists': { count: 6, tone: 'red' },
  'shell.pages.members': { count: 31, tone: 'blue' },
  'shell.pages.tokens': { count: 34, tone: 'blue' },
  'shell.pages.deletions': { count: 1, tone: 'red' },
  'shell.pages.silence': { count: 2, tone: 'red' },
}

const tones = {
  red: 'bg-[#fdecec] text-[#c81e1e]',
  blue: 'bg-[#eaf0ff] text-[#1d4ed8]',
}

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
          {{ t(area.label) }}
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
                  <span>{{ t(entry.label) }}</span>
                </Link>
              </SidebarMenuButton>
              <SidebarMenuBadge v-if="badges[entry.label]" :class="[badge, tones[badges[entry.label]!.tone]]">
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
                <span>{{ t(entry.label) }}</span>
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
    <SidebarFooter class="p-3 [@media(max-height:760px)]:hidden">
      <div class="space-y-2.5 rounded-xl bg-muted p-3">
        <div class="flex items-center gap-2">
          <span class="grid size-6 shrink-0 place-items-center rounded-md bg-background text-good shadow-xs" aria-hidden="true">
            <Plug class="size-3.5" />
          </span>
          <span class="min-w-0 flex-1 truncate text-[13px] font-medium">{{ t('plugin.healthy') }}</span>
          <span class="rounded-md border bg-background px-1.5 py-px text-[11px] font-medium tabular-nums">0.1.1</span>
        </div>
        <div class="flex items-center justify-between gap-2 text-xs">
          <span class="truncate text-muted-foreground">{{ t('term.seen') }} · {{ t('ago.minute', { n: 12 }) }}</span>
          <Link to="/me/plugin" class="shrink-0 font-medium text-primary hover:underline">
            {{ t('shell.pages.plugin') }}
          </Link>
        </div>
      </div>
    </SidebarFooter>
  </Sidebar>
</template>
