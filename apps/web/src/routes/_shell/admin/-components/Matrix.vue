<script setup lang="ts">
import { Check } from '@lucide/vue'
import { Checkbox } from '@tandem/shadcn/components/checkbox'
import { Tooltip, TooltipContent, TooltipTrigger } from '@tandem/shadcn/components/tooltip'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRegistry } from '../../../../composables'

withDefaults(defineProps<{ editable?: boolean }>(), { editable: false })

const model = defineModel<string[]>({ required: true })

const { t } = useI18n()
const { registry, named, permission } = useRegistry()

const split = (name: string) => {
  const parts = name.split('.')
  return { domain: parts[0] ?? name, resource: parts.slice(1, -1).join('.') || name, action: parts.at(-1) ?? name }
}

const bindable = computed(() => (registry.value?.permissions ?? []).filter((item) => !item.scopes.includes('system') && item.principals.some((principal) => principal !== 'key')))
const actions = computed(() => [...new Set(bindable.value.map((item) => split(item.name).action))])
const domains = computed(() =>
  [...new Set(bindable.value.map((item) => split(item.name).domain))].map((domain) => {
    const items = bindable.value.filter((item) => split(item.name).domain === domain)
    return {
      domain,
      rows: [...new Set(items.map((item) => split(item.name).resource))].map((resource) => ({
        resource,
        cells: Object.fromEntries(items.filter((item) => split(item.name).resource === resource).map((item) => [split(item.name).action, item])),
      })),
    }
  }),
)

const where = (scopes: string[]) => scopes.map((type) => t(type === 'unit' || type === 'project' ? `object.${type}` : `scope.${type}`)).join(t('ui.comma'))

function toggle(name: string, checked: boolean) {
  model.value = checked ? [...model.value, name] : model.value.filter((item) => item !== name)
}
</script>

<template>
  <div class="overflow-x-auto rounded-lg border">
    <table class="w-full text-[13px]">
      <thead class="bg-muted/60 text-xs text-muted-foreground">
        <tr>
          <th scope="col" class="h-9 px-4 text-left font-normal">
            {{ t('roles.resource') }}
          </th>
          <th v-for="action in actions" :key="action" scope="col" class="h-9 px-3 text-center font-normal">
            {{ named(`action.${action}`, action) }}
          </th>
        </tr>
      </thead>
      <tbody v-for="group in domains" :key="group.domain">
        <tr class="border-t bg-muted/25">
          <th :colspan="actions.length + 1" scope="colgroup" class="px-4 py-1.5 text-left text-xs font-medium text-muted-foreground">
            {{ named(`domain.${group.domain}`, group.domain) }}
          </th>
        </tr>
        <tr v-for="row in group.rows" :key="row.resource" class="border-t">
          <th scope="row" class="px-4 py-2 text-left font-normal">
            {{ named(`resource.${row.resource}`, row.resource) }}
          </th>
          <td v-for="action in actions" :key="action" class="px-3 py-2 text-center">
            <Tooltip v-if="row.cells[action]">
              <TooltipTrigger as-child>
                <span class="inline-grid size-5 place-items-center align-middle">
                  <Checkbox
                    v-if="editable"
                    :model-value="model.includes(row.cells[action].name)"
                    :aria-label="permission(row.cells[action].name)"
                    @update:model-value="(checked) => toggle(row.cells[action]!.name, checked === true)"
                  />
                  <Check v-else-if="model.includes(row.cells[action].name)" class="size-4 text-primary" :aria-label="permission(row.cells[action].name)" />
                  <span v-else class="size-1.5 rounded-full bg-border" aria-hidden="true" />
                </span>
              </TooltipTrigger>
              <TooltipContent class="max-w-64">
                <p class="font-medium">
                  {{ permission(row.cells[action].name) }}
                </p>
                <p class="font-mono text-[11px] opacity-80">
                  {{ row.cells[action].name }}
                </p>
                <p class="mt-1 opacity-80">
                  {{ t('roles.bindable', { scopes: where(row.cells[action].scopes) }) }}
                </p>
              </TooltipContent>
            </Tooltip>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
