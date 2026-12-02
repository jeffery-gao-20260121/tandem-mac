<script setup lang="ts">
import { Bell, BookOpen, CircleHelp, Command, LifeBuoy } from '@lucide/vue'
import { Feed, Tag } from '@tandem/components'
import { Button } from '@tandem/shadcn/components/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuShortcut,
  DropdownMenuTrigger,
} from '@tandem/shadcn/components/dropdown-menu'
import { Popover, PopoverContent, PopoverTrigger } from '@tandem/shadcn/components/popover'
import { Tooltip, TooltipContent, TooltipTrigger } from '@tandem/shadcn/components/tooltip'
import { Link } from '@tanstack/vue-router'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Logo } from '../../../components'
import { areas, useArea } from './menu'

const emit = defineEmits<{ command: [] }>()

const { t } = useI18n()
const area = useArea()

const unread = ref(true)
const notifications = computed(() => [
  { id: 'share', title: t('notice.shared', { name: 'Lin Xiao' }), meta: t('ago.minute', { n: 12 }) },
  { id: 'device', title: t('notice.device', { name: 'Wang Lei' }), meta: t('ago.minute', { n: 25 }) },
  { id: 'silence', title: t('notice.silent', { name: 'Zheng Nan' }), meta: t('ago.hour', { n: 1 }) },
])

const button = 'size-9 rounded-xl text-foreground/60 hover:bg-background hover:text-foreground'
</script>

<template>
  <nav class="flex w-14 shrink-0 flex-col items-center gap-2 py-3" :aria-label="t('shell.navigation')">
    <Tooltip v-for="item in areas" :key="item.key">
      <TooltipTrigger as-child>
        <Button
          variant="ghost"
          size="icon"
          as-child
          :class="[button, item.key === area.key && 'bg-primary/10 text-primary hover:bg-primary/10 hover:text-primary']"
        >
          <Link v-bind="item.pages[0]!.link" :aria-label="t(item.label)" :aria-current="item.key === area.key ? 'true' : undefined">
            <component :is="item.icon" />
          </Link>
        </Button>
      </TooltipTrigger>
      <TooltipContent side="right">
        {{ t(item.label) }}
      </TooltipContent>
    </Tooltip>
    <div class="mt-auto flex flex-col items-center gap-2">
      <DropdownMenu>
        <DropdownMenuTrigger as-child>
          <Button variant="ghost" size="icon" :class="button" :aria-label="t('shell.help')">
            <CircleHelp />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent side="right" align="end" class="w-52">
          <DropdownMenuLabel>{{ t('shell.help') }}</DropdownMenuLabel>
          <DropdownMenuSeparator />
          <DropdownMenuItem>
            <BookOpen />
            {{ t('shell.docs') }}
          </DropdownMenuItem>
          <DropdownMenuItem @select="emit('command')">
            <Command />
            {{ t('shell.command') }}
            <DropdownMenuShortcut>⌘K</DropdownMenuShortcut>
          </DropdownMenuItem>
          <DropdownMenuItem>
            <LifeBuoy />
            {{ t('shell.support') }}
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
      <Popover>
        <PopoverTrigger as-child>
          <Button variant="ghost" size="icon" class="relative" :class="button" :aria-label="t('shell.notifications')">
            <Bell />
            <span v-if="unread" class="absolute top-2 right-2.5 size-1.5 rounded-full bg-bad ring-2 ring-background" aria-hidden="true" />
          </Button>
        </PopoverTrigger>
        <PopoverContent side="right" align="end" class="w-80 p-0">
          <div class="flex items-center justify-between gap-2 border-b px-4 py-3">
            <span class="flex items-center gap-2 font-semibold">
              {{ t('shell.notifications') }}
              <Tag v-if="unread" tone="blue">
                {{ t('shell.unread', { n: notifications.length }) }}
              </Tag>
            </span>
            <Button variant="ghost" size="xs" :disabled="!unread" @click="unread = false">
              {{ t('shell.read') }}
            </Button>
          </div>
          <div class="p-4">
            <Feed :items="notifications" />
          </div>
        </PopoverContent>
      </Popover>
      <Link to="/" class="mt-1 grid size-9 place-items-center rounded-xl bg-foreground text-background outline-none focus-visible:ring-3 focus-visible:ring-ring/50" aria-label="Tandem">
        <Logo class="size-6" />
      </Link>
    </div>
  </nav>
</template>
