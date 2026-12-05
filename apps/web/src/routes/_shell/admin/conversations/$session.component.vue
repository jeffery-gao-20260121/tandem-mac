<script setup lang="ts">
import { ArrowLeft, Search } from '@lucide/vue'
import { Page, Panel } from '@tandem/components'
import { Button } from '@tandem/shadcn/components/button'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@tandem/shadcn/components/input-group'
import { getRouteApi, Link } from '@tanstack/vue-router'
import { useI18n } from 'vue-i18n'
import { useCrumb } from '../../-components'
import { Exchange } from '../../../../components'
import { useTranscript } from '../../../../composables'

const route = getRouteApi('/_shell/admin/conversations/$session')
const params = route.useParams()

const { t, d } = useI18n()

const { query, turns, title, description, message } = useTranscript(() => params.value.session)
const jump = (number: number) => document.getElementById(`turn-${number}`)?.scrollIntoView({ behavior: 'smooth', block: 'start' })

useCrumb(title)
</script>

<template>
  <Page :title="title" :description="description">
    <template #actions>
      <Button variant="ghost" size="sm" class="font-normal" as-child>
        <Link to="/admin/conversations">
          <ArrowLeft />
          {{ t('conversations.back') }}
        </Link>
      </Button>
    </template>

    <div class="grid items-start gap-4 lg:grid-cols-[18rem_minmax(0,1fr)]">
      <Panel :title="t('conversations.turns')" class="lg:sticky lg:top-4">
        <InputGroup>
          <InputGroupInput v-model="query" type="search" :placeholder="t('conversations.search')" :aria-label="t('conversations.search')" />
          <InputGroupAddon>
            <Search />
          </InputGroupAddon>
        </InputGroup>
        <ol v-if="turns.length" class="-mx-2 mt-3 max-h-[60svh] space-y-0.5 overflow-y-auto">
          <li v-for="turn in turns" :key="turn.turn">
            <button type="button" class="flex w-full flex-col gap-0.5 rounded-md px-2 py-1.5 text-left transition-colors outline-none hover:bg-muted focus-visible:ring-3 focus-visible:ring-ring/50" @click="jump(turn.turn)">
              <span class="text-xs text-muted-foreground">{{ t('conversations.turn', { n: turn.turn }) }} · {{ d(new Date(turn.started_at), 'clock') }}</span>
              <span class="truncate">{{ turn.prompt }}</span>
            </button>
          </li>
        </ol>
        <p v-else class="py-6 text-center text-muted-foreground">
          {{ message }}
        </p>
      </Panel>

      <div class="min-w-0 space-y-4">
        <Exchange v-for="turn in turns" :id="`turn-${turn.turn}`" :key="turn.turn" :session="params.session" :turn="turn" />
      </div>
    </div>
  </Page>
</template>
