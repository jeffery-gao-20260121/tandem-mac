<script setup lang="ts">
import type { Project, Rule } from '@tandem/models/api'
import { Plus, Trash2 } from '@lucide/vue'
import { Panel } from '@tandem/components'
import { rulePriorityMax, rulePriorityMin } from '@tandem/models/api'
import { useSaveProjectRules } from '@tandem/queries/api'
import { Button } from '@tandem/shadcn/components/button'
import { Input } from '@tandem/shadcn/components/input'
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { Selector } from '../../../../../components'
import { useRegistry } from '../../../../../composables'
import { complete, trimmed } from '../../../../../utils'

interface Draft {
  priority: number
  selector: Record<string, string>
}

const props = defineProps<{ project: Project; writable: boolean }>()

const { t } = useI18n()
const { registry, label } = useRegistry()
const { mutate, isPending } = useSaveProjectRules()

const fields = computed(() => (registry.value?.labels ?? []).filter((item) => item.rules).map((item) => ({ key: item.key, label: label(item.key), length: item.length })))

const read = (rules: Rule[]): Draft[] => [...rules].sort((a, b) => a.priority - b.priority).map((rule) => ({ priority: rule.priority, selector: { ...rule.selector } }))
const write = (drafts: Draft[]): Rule[] => drafts.map((draft) => ({ priority: draft.priority, selector: trimmed(draft.selector) }))

const rules = ref<Draft[]>(read(props.project.rules))
const changed = computed(() => JSON.stringify(write(rules.value)) !== JSON.stringify(write(read(props.project.rules))))

const valid = computed(() =>
  rules.value.every((rule) => Number.isInteger(rule.priority) && rule.priority >= rulePriorityMin && rule.priority <= rulePriorityMax && complete(rule.selector, fields.value)),
)

function add() {
  const key = fields.value[0]?.key
  if (key) rules.value = [...rules.value, { priority: 100, selector: { [key]: '' } }]
}

function save() {
  mutate({ project: props.project.slug, data: { rules: write(rules.value) } }, { onSuccess: () => toast.success(t('project.saved')) })
}

watch(() => props.project.rules, (next) => (rules.value = read(next)))
</script>

<template>
  <Panel :title="t('project.rules')" :description="t('project.matching')">
    <template v-if="writable" #actions>
      <Button variant="outline" size="sm" class="font-normal" :disabled="!changed || isPending" @click="rules = read(project.rules)">
        {{ t('ui.discard') }}
      </Button>
      <Button size="sm" :disabled="!changed || !valid || isPending" @click="save">
        {{ t('ui.save') }}
      </Button>
    </template>
    <ol v-if="rules.length" class="grid gap-3">
      <li v-for="(rule, index) in rules" :key="index" class="grid gap-3 rounded-lg border bg-background p-3.5">
        <div class="flex flex-wrap items-center gap-3">
          <span class="text-xs font-medium text-muted-foreground">{{ t('project.rule', { n: index + 1 }) }}</span>
          <label class="flex items-center gap-2 text-xs text-muted-foreground">
            {{ t('project.priority') }}
            <Input
              type="number"
              class="h-7 w-20"
              :min="rulePriorityMin"
              :max="rulePriorityMax"
              :disabled="!writable"
              :model-value="rule.priority"
              @update:model-value="(value) => (rule.priority = Number(value))"
            />
          </label>
          <Button v-if="writable" variant="ghost" size="icon-xs" class="ml-auto text-muted-foreground" :aria-label="t('project.drop')" @click="rules = rules.filter((_item, position) => position !== index)">
            <Trash2 />
          </Button>
        </div>
        <Selector v-model="rule.selector" :fields="fields" :disabled="!writable" />
      </li>
    </ol>
    <p v-else class="py-6 text-center text-muted-foreground">
      {{ t('project.unruled') }}
    </p>
    <Button v-if="writable && fields.length" variant="outline" size="sm" class="w-fit font-normal" @click="add">
      <Plus class="text-muted-foreground" />
      {{ t('project.add') }}
    </Button>
  </Panel>
</template>
