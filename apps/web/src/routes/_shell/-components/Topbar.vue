<script setup lang="ts">
import { Building2, ChevronsUpDown, Languages, LogOut, PanelLeftOpen, Search, ServerCog, Sparkles } from '@lucide/vue'
import { tones } from '@tandem/components'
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
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useIdentity, useImpersonation, useOrganization, useSignOut } from '../../../composables'
import { useActions, useArea, useAreas, useTrail } from './menu'

const emit = defineEmits<{ search: [] }>()

const { t } = useI18n()
const { language, languages } = useLanguage()
const { open, setOpen } = useSidebar()
const area = useArea()
const visible = useAreas()
const actions = useActions()
const trail = useTrail()

const { me, name, email, initials } = useIdentity()
const { enter } = useOrganization()
const { impersonate } = useImpersonation()
const { mutate: logout } = useSignOut()

const personal = computed(() => visible.value.find((item) => item.key === 'me')?.entries ?? [])
const switchable = computed(() => !!me.value && !me.value.confined && (me.value.admin || me.value.organizations.some((item) => item.id !== me.value?.organization?.id)))

function choose(organization: unknown) {
  if (typeof organization !== 'string' || organization === me.value?.organization?.id) return
  if (me.value?.admin) impersonate({ organization })
  else enter({ organization })
}
</script>

<template>
  <header class="flex h-14 shrink-0 items-center gap-3 border-b px-5">
    <Button v-if="!open" variant="ghost" size="icon-sm" class="text-muted-foreground" :aria-label="t('shell.expand')" @click="setOpen(true)">
      <PanelLeftOpen />
    </Button>
    <Breadcrumb v-if="area">
      <BreadcrumbList class="flex-nowrap text-[13px]">
        <BreadcrumbItem>
          <BreadcrumbLink as-child>
            <Link v-bind="area.entries[0]!.link" class="flex items-center gap-1.5 text-muted-foreground/80">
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
      <DropdownMenu v-if="switchable">
        <DropdownMenuTrigger as-child>
          <Button variant="ghost" size="sm" class="max-w-56 font-normal">
            <component :is="me?.organization ? Building2 : ServerCog" class="text-muted-foreground" />
            <span class="truncate">{{ me?.organization?.name ?? (me?.admin ? t('shell.areas.system') : t('shell.choose')) }}</span>
            <ChevronsUpDown class="text-muted-foreground" />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" class="max-h-96 w-64 overflow-y-auto">
          <DropdownMenuLabel class="text-xs font-normal text-muted-foreground">
            {{ t('shell.organization') }}
          </DropdownMenuLabel>
          <DropdownMenuRadioGroup :model-value="me?.organization?.id" @update:model-value="choose">
            <DropdownMenuRadioItem v-for="item in me?.organizations" :key="item.id" :value="item.id" :disabled="!item.active && !me?.admin">
              <span class="truncate">{{ item.name }}</span>
              <span v-if="!item.active" class="ml-auto shrink-0 text-xs text-muted-foreground">{{ t('state.inactive') }}</span>
            </DropdownMenuRadioItem>
          </DropdownMenuRadioGroup>
        </DropdownMenuContent>
      </DropdownMenu>
      <span v-else-if="me?.organization" class="flex max-w-56 items-center gap-1.5 px-2 text-[13px] text-muted-foreground">
        <Building2 class="size-4 shrink-0" />
        <span class="truncate">{{ me.organization.name }}</span>
      </span>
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
              <AvatarFallback class="text-xs font-semibold" :class="tones.blue">
                {{ initials }}
              </AvatarFallback>
            </Avatar>
          </button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" class="w-60">
          <DropdownMenuLabel class="font-normal">
            <span class="block truncate font-semibold">{{ name }}</span>
            <span v-if="email" class="block truncate text-xs text-muted-foreground">{{ email }}</span>
          </DropdownMenuLabel>
          <template v-if="personal.length">
            <DropdownMenuSeparator />
            <DropdownMenuItem v-for="item in personal" :key="item.label" as-child>
              <Link v-bind="item.link">
                <component :is="item.icon" />
                {{ item.title }}
              </Link>
            </DropdownMenuItem>
          </template>
          <DropdownMenuSeparator />
          <DropdownMenuItem @select="logout()">
            <LogOut />
            {{ t('shell.logout') }}
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
      <DropdownMenu v-if="actions.length">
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
              {{ item.title }}
            </Link>
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    </div>
  </header>
</template>
