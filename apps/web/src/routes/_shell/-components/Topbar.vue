<script setup lang="ts">
import { Languages, LogOut, Moon, PanelLeftOpen, Search, Sparkles } from '@lucide/vue'
import { useLanguage } from '@tandem/composables'
import { Avatar, AvatarFallback } from '@tandem/shadcn/components/avatar'
import { Breadcrumb, BreadcrumbItem, BreadcrumbLink, BreadcrumbList, BreadcrumbPage, BreadcrumbSeparator } from '@tandem/shadcn/components/breadcrumb'
import { Button } from '@tandem/shadcn/components/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@tandem/shadcn/components/dropdown-menu'
import { Kbd } from '@tandem/shadcn/components/kbd'
import { useSidebar } from '@tandem/shadcn/components/sidebar'
import { Link } from '@tanstack/vue-router'
import { useI18n } from 'vue-i18n'
import { actions, areas, useArea, useTrail } from './menu'

const emit = defineEmits<{ search: [] }>()

const { t } = useI18n()
const { language, languages } = useLanguage()
const { open, setOpen } = useSidebar()
const area = useArea()
const trail = useTrail()

const personal = areas.find((item) => item.key === 'me')!.pages
</script>

<template>
  <header class="flex h-14 shrink-0 items-center gap-3 border-b px-5">
    <Button v-if="!open" variant="ghost" size="icon-sm" class="text-muted-foreground" :aria-label="t('shell.expand')" @click="setOpen(true)">
      <PanelLeftOpen />
    </Button>
    <Breadcrumb>
      <BreadcrumbList class="flex-nowrap text-[13px]">
        <BreadcrumbItem>
          <BreadcrumbLink as-child>
            <Link v-bind="area.pages[0]!.link" class="flex items-center gap-1.5 text-muted-foreground/80">
              <component :is="area.icon" class="size-3.5" />
              {{ t(area.label) }}
            </Link>
          </BreadcrumbLink>
        </BreadcrumbItem>
        <template v-for="(item, index) in trail" :key="item.id">
          <BreadcrumbSeparator />
          <BreadcrumbItem>
            <BreadcrumbPage v-if="index === trail.length - 1" class="rounded-md bg-muted px-2 py-1 font-medium">
              {{ item.label }}
            </BreadcrumbPage>
            <BreadcrumbLink v-else as-child>
              <Link :to="item.to" :params="item.params" class="text-muted-foreground/80">
                {{ item.label }}
              </Link>
            </BreadcrumbLink>
          </BreadcrumbItem>
        </template>
      </BreadcrumbList>
    </Breadcrumb>
    <button
      type="button"
      class="ml-3 flex h-8 w-52 items-center gap-2 rounded-lg border border-input px-2.5 text-[13px] text-muted-foreground transition-colors outline-none hover:bg-muted/60 focus-visible:ring-3 focus-visible:ring-ring/50"
      @click="emit('search')"
    >
      <Search class="size-3.5" aria-hidden="true" />
      {{ t('shell.search') }}
      <Kbd class="ml-auto bg-transparent">⌘+K</Kbd>
    </button>
    <div class="ml-auto flex items-center gap-1.5">
      <DropdownMenu>
        <DropdownMenuTrigger as-child>
          <Button variant="ghost" size="icon-sm" :aria-label="t('shell.language')">
            <Languages />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" class="w-40">
          <DropdownMenuLabel class="text-xs font-normal text-muted-foreground">
            {{ t('shell.language') }}
          </DropdownMenuLabel>
          <DropdownMenuSeparator />
          <DropdownMenuRadioGroup v-model="language">
            <DropdownMenuRadioItem v-for="item in languages" :key="item.value" :value="item.value">
              {{ item.label }}
            </DropdownMenuRadioItem>
          </DropdownMenuRadioGroup>
        </DropdownMenuContent>
      </DropdownMenu>
      <DropdownMenu>
        <DropdownMenuTrigger as-child>
          <button type="button" class="rounded-full outline-none focus-visible:ring-3 focus-visible:ring-ring/50" :aria-label="t('shell.account')">
            <Avatar class="size-8 border">
              <AvatarFallback class="bg-[#eaf0ff] text-xs font-semibold text-[#1d4ed8]">
                CM
              </AvatarFallback>
            </Avatar>
          </button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" class="w-56">
          <DropdownMenuLabel class="font-normal">
            <span class="block font-semibold">Chen Mo</span>
            <span class="block text-xs text-muted-foreground">chen.mo@example.com · MSPbots</span>
          </DropdownMenuLabel>
          <DropdownMenuSeparator />
          <DropdownMenuItem v-for="item in personal" :key="item.label" as-child>
            <Link v-bind="item.link">
              <component :is="item.icon" />
              {{ t(item.label) }}
            </Link>
          </DropdownMenuItem>
          <DropdownMenuSeparator />
          <DropdownMenuItem>
            <LogOut />
            {{ t('shell.logout') }}
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
      <Button variant="ghost" size="icon-sm" :aria-label="t('shell.theme')">
        <Moon />
      </Button>
      <DropdownMenu>
        <DropdownMenuTrigger as-child>
          <Button size="icon-sm" class="bg-foreground bg-none text-background hover:bg-foreground/90" :aria-label="t('shell.assistant')">
            <Sparkles />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" class="w-56">
          <DropdownMenuLabel>{{ t('shell.assistant') }}</DropdownMenuLabel>
          <DropdownMenuSeparator />
          <DropdownMenuItem v-for="item in actions" :key="item.label" as-child>
            <Link v-bind="item.link">
              <component :is="item.icon" />
              {{ t(item.label) }}
            </Link>
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    </div>
  </header>
</template>
