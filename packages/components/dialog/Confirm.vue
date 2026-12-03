<script setup lang="ts">
import type { ButtonVariants } from '@tandem/shadcn/components/button'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@tandem/shadcn/components/alert-dialog'
import { useI18n } from 'vue-i18n'

withDefaults(defineProps<{ title: string; description: string; action: string; variant?: ButtonVariants['variant'] }>(), { variant: 'destructive' })

const open = defineModel<boolean>('open', { required: true })

const emit = defineEmits<{ confirm: [] }>()

const { t } = useI18n()
</script>

<template>
  <AlertDialog v-model:open="open">
    <AlertDialogContent>
      <AlertDialogHeader>
        <AlertDialogTitle>{{ title }}</AlertDialogTitle>
        <AlertDialogDescription>{{ description }}</AlertDialogDescription>
      </AlertDialogHeader>
      <slot />
      <AlertDialogFooter>
        <AlertDialogCancel>{{ t('ui.cancel') }}</AlertDialogCancel>
        <AlertDialogAction :variant="variant" @click="emit('confirm')">
          {{ action }}
        </AlertDialogAction>
      </AlertDialogFooter>
    </AlertDialogContent>
  </AlertDialog>
</template>
