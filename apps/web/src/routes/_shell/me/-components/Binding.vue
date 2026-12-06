<script setup lang="ts">
import { Copy } from '@lucide/vue'
import { useCopy } from '@tandem/composables'
import { Button } from '@tandem/shadcn/components/button'
import { Stepper, StepperDescription, StepperIndicator, StepperItem, StepperSeparator, StepperTitle } from '@tandem/shadcn/components/stepper'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
const copy = useCopy()

const steps = ['open', 'approve', 'use'] as const
const command = `/tandem-login ${new URL(import.meta.env.BASE_URL, window.location.origin).href.replace(/\/$/, '')}`
</script>

<template>
  <Stepper :model-value="1" orientation="vertical" class="flex-col gap-0">
    <StepperItem v-for="(step, index) in steps" :key="step" :step="index + 1" class="relative items-start gap-4 pb-7 last:pb-0">
      <StepperSeparator v-if="index < steps.length - 1" class="absolute top-10 bottom-2 left-4 w-px -translate-x-1/2 bg-border" />
      <StepperIndicator class="size-8 shrink-0 border bg-card text-[13px] font-semibold text-muted-foreground group-data-[state=active]:border-primary">
        {{ index + 1 }}
      </StepperIndicator>
      <div class="flex min-w-0 flex-1 flex-col gap-1 pt-1">
        <StepperTitle class="text-sm font-semibold whitespace-normal">
          {{ t(`plugin.steps.${step}.title`) }}
        </StepperTitle>
        <StepperDescription class="text-[13px]">
          {{ t(`plugin.steps.${step}.detail`) }}
        </StepperDescription>
        <div v-if="step === 'open'" class="mt-2 flex w-fit max-w-full items-center gap-1 rounded-md border bg-muted/60 py-1 pr-1 pl-3">
          <code class="min-w-0 font-mono text-[13px] break-all">{{ command }}</code>
          <Button variant="ghost" size="icon-xs" :aria-label="t('plugin.command')" @click="copy(command)">
            <Copy />
          </Button>
        </div>
      </div>
    </StepperItem>
  </Stepper>
</template>
