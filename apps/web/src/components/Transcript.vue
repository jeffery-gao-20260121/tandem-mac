<script setup lang="ts">
import { Maximize2, Search } from '@lucide/vue'
import { Button } from '@tandem/shadcn/components/button'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@tandem/shadcn/components/input-group'
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from '@tandem/shadcn/components/sheet'
import { Tooltip, TooltipContent, TooltipTrigger } from '@tandem/shadcn/components/tooltip'
import { Link } from '@tanstack/vue-router'
import { useI18n } from 'vue-i18n'
import Exchange from './Exchange.vue'
import { useTranscript } from '../composables'

const props = defineProps<{ session: string }>()

const open = defineModel<boolean>('open', { required: true })

const { t } = useI18n()

const { query, turns, title, description, message } = useTranscript(() => props.session, open)
</script>

<template>
  <Sheet v-model:open="open">
    <SheetContent class="w-full gap-0 outline-none sm:max-w-3xl" @open-auto-focus.prevent="(event: Event) => (event.target as HTMLElement).focus()">
      <SheetHeader class="gap-1 border-b pt-2">
        <div class="flex items-center gap-2 pr-8">
          <SheetTitle class="min-w-0 flex-1 truncate text-base">
            {{ title }}
          </SheetTitle>
          <Tooltip>
            <TooltipTrigger as-child>
              <Button variant="ghost" size="icon-sm" class="text-muted-foreground" as-child>
                <Link to="/admin/conversations/$session" :params="{ session }" :aria-label="t('conversations.expand')">
                  <Maximize2 />
                </Link>
              </Button>
            </TooltipTrigger>
            <TooltipContent>
              {{ t('conversations.expand') }}
            </TooltipContent>
          </Tooltip>
        </div>
        <SheetDescription class="truncate text-xs" :title="description">
          {{ description }}
        </SheetDescription>
        <InputGroup class="mt-2">
          <InputGroupInput v-model="query" type="search" :placeholder="t('conversations.search')" :aria-label="t('conversations.search')" />
          <InputGroupAddon>
            <Search />
          </InputGroupAddon>
        </InputGroup>
      </SheetHeader>
      <div :data-scroll-restoration-id="session" class="min-h-0 flex-1 space-y-4 overflow-y-auto bg-canvas p-4">
        <Exchange v-for="turn in turns" :key="turn.turn" :session="session" :turn="turn" />
        <p v-if="!turns.length" class="py-6 text-center text-muted-foreground">
          {{ message }}
        </p>
      </div>
    </SheetContent>
  </Sheet>
</template>
