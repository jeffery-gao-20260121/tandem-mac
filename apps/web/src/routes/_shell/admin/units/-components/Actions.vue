<script setup lang="ts">
import type { Unit } from '@tandem/models/api'
import type { Operation } from './operation'
import { ArrowRightLeft, Ellipsis, FolderPlus, Pencil, Trash2 } from '@lucide/vue'
import { useAccess } from '@tandem/composables'
import { Button } from '@tandem/shadcn/components/button'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger } from '@tandem/shadcn/components/dropdown-menu'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

const props = withDefaults(defineProps<{ unit?: Unit; empty?: boolean; size?: 'icon-sm' | 'icon-xs' }>(), { unit: undefined, empty: false, size: 'icon-sm' })

const emit = defineEmits<{ operate: [operation: Operation] }>()

const { t } = useI18n()
const allows = useAccess()

const writable = computed(() => allows({ permission: 'iam.units.write', anchors: [props.unit ? `unit:${props.unit.path}` : 'organization'] }))
</script>

<template>
  <DropdownMenu v-if="writable">
    <DropdownMenuTrigger as-child>
      <Button :variant="size === 'icon-sm' ? 'outline' : 'ghost'" :size="size" class="text-muted-foreground" :aria-label="t('ui.actions')" @click.stop @keydown.enter.stop>
        <Ellipsis />
      </Button>
    </DropdownMenuTrigger>
    <DropdownMenuContent align="end" class="w-44" @click.stop>
      <DropdownMenuItem v-if="unit" @select="emit('operate', { kind: 'edit', unit })">
        <Pencil />
        {{ t('ui.edit') }}
      </DropdownMenuItem>
      <DropdownMenuItem v-if="unit" @select="emit('operate', { kind: 'move', unit })">
        <ArrowRightLeft />
        {{ t('units.move') }}
      </DropdownMenuItem>
      <DropdownMenuItem @select="emit('operate', { kind: 'create', parent: unit?.path ?? '' })">
        <FolderPlus />
        {{ unit ? t('units.child') : t('units.create') }}
      </DropdownMenuItem>
      <template v-if="unit && empty">
        <DropdownMenuSeparator />
        <DropdownMenuItem variant="destructive" @select="emit('operate', { kind: 'remove', unit })">
          <Trash2 />
          {{ t('ui.delete') }}
        </DropdownMenuItem>
      </template>
    </DropdownMenuContent>
  </DropdownMenu>
</template>
