<script setup lang="ts">
import { Check, Copy, KeyRound } from '@lucide/vue'
import { Badge } from '@tandem/shadcn/components/badge'
import { useCopy } from '@tandem/composables'
import { useCreateInstallCode } from '@tandem/queries/api'
import { Button } from '@tandem/shadcn/components/button'
import { Stepper, StepperDescription, StepperIndicator, StepperItem, StepperSeparator, StepperTitle } from '@tandem/shadcn/components/stepper'
import { useIntervalFn, useNow } from '@vueuse/core'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Personal } from '../../../../components'

const { t } = useI18n()
const copy = useCopy()
const now = useNow({ scheduler: (callback) => useIntervalFn(callback, 1000) })

const { mutate: generate, data: issued, isPending: generating } = useCreateInstallCode()

const seconds = computed(() => (issued.value ? Math.max(0, Math.ceil((new Date(issued.value.expires_at).getTime() - now.value.getTime()) / 1000)) : 0))
const countdown = computed(() => `${Math.floor(seconds.value / 60)}:${String(seconds.value % 60).padStart(2, '0')}`)

const steps = ['run', 'paste', 'restart'] as const
const command = '/tandem-login'
</script>

<template>
  <Stepper :model-value="issued ? 2 : 1" orientation="vertical" class="flex-col gap-0">
    <StepperItem v-for="(step, index) in steps" :key="step" v-slot="{ state }" :step="index + 1" class="relative items-start gap-4 pb-7 last:pb-0">
      <StepperSeparator v-if="index < steps.length - 1" class="absolute top-10 bottom-2 left-4 w-px -translate-x-1/2 bg-border group-data-[state=completed]:bg-primary/40" />
      <StepperIndicator class="size-8 shrink-0 border bg-card text-[13px] font-semibold text-muted-foreground group-data-[state=active]:border-primary group-data-[state=completed]:border-primary/40 group-data-[state=completed]:bg-primary/10 group-data-[state=completed]:text-primary">
        <Check v-if="state === 'completed'" class="size-4" />
        <template v-else>
          {{ index + 1 }}
        </template>
      </StepperIndicator>
      <div class="flex min-w-0 flex-1 flex-col gap-1 pt-1">
        <StepperTitle class="text-sm font-semibold whitespace-normal">
          {{ t(`plugin.steps.${step}.title`) }}
        </StepperTitle>
        <StepperDescription class="text-[13px]">
          {{ t(`plugin.steps.${step}.detail`) }}
        </StepperDescription>
        <div v-if="step === 'run'" class="mt-2 flex w-fit items-center gap-1 rounded-md border bg-muted/60 py-1 pr-1 pl-3">
          <code class="font-mono text-[13px]">{{ command }}</code>
          <Button variant="ghost" size="icon-xs" :aria-label="t('plugin.command')" @click="copy(command)">
            <Copy />
          </Button>
        </div>
        <div v-else-if="step === 'paste'" class="mt-2 flex flex-wrap items-center gap-3">
          <template v-if="issued">
            <div class="flex items-center gap-2 rounded-lg border bg-muted/60 py-2 pr-2 pl-4" :class="{ 'opacity-50': !seconds }">
              <code class="font-mono text-2xl font-semibold tracking-[0.2em]">{{ issued.code }}</code>
              <Button variant="ghost" size="icon-sm" :disabled="!seconds" :aria-label="t('plugin.copy')" @click="copy(issued.code)">
                <Copy />
              </Button>
            </div>
            <Badge :variant="seconds ? 'orange' : 'gray'">
              {{ seconds ? t('plugin.expires', { time: countdown }) : t('plugin.expired') }}
            </Badge>
            <Button variant="link" size="sm" class="px-0 font-normal" :disabled="generating" @click="generate()">
              {{ t('plugin.again') }}
            </Button>
          </template>
          <Personal v-else v-slot="{ disabled }">
            <Button size="sm" :disabled="disabled || generating" @click="generate()">
              <KeyRound />
              {{ t('plugin.generate') }}
            </Button>
          </Personal>
        </div>
      </div>
    </StepperItem>
  </Stepper>
</template>
