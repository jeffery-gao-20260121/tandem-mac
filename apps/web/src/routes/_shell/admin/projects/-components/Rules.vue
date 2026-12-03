<script setup lang="ts">
import type { Project, Rule } from '@tandem/models/api'
import { Plus, Trash2, X } from '@lucide/vue'
import { Choice, Panel } from '@tandem/components'
import { rulePriorityMax, rulePriorityMin } from '@tandem/models/api'
import { useSaveProjectRules } from '@tandem/queries/api'
import { Button } from '@tandem/shadcn/components/button'
import { Input } from '@tandem/shadcn/components/input'
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { useRegistry } from '../../../../../composables'

interface Condition {
  key: string
  pattern: string
}

interface Draft {
  priority: number
  conditions: Condition[]
}

const props = defineProps<{ project: Project; writable: boolean }>()

const { t } = useI18n()
const { registry, label } = useRegistry()
const { mutate, isPending } = useSaveProjectRules()

const labels = computed(() => (registry.value?.labels ?? []).filter((item) => item.rules))
const options = computed(() => labels.value.map((item) => ({ value: item.key, label: label(item.key) })))

const read = (rules: Rule[]): Draft[] =>
  [...rules].sort((a, b) => a.priority - b.priority).map((rule) => ({ priority: rule.priority, conditions: Object.entries(rule.selector).map(([key, pattern]) => ({ key, pattern })) }))
const write = (drafts: Draft[]): Rule[] => drafts.map((draft) => ({ priority: draft.priority, selector: Object.fromEntries(draft.conditions.map((condition) => [condition.key, condition.pattern.trim()])) }))

const rules = ref<Draft[]>(read(props.project.rules))
const changed = computed(() => JSON.stringify(write(rules.value)) !== JSON.stringify(write(read(props.project.rules))))

const limit = (key: string) => labels.value.find((item) => item.key === key)?.length ?? 0
const valid = computed(() =>
  rules.value.every(
    (rule) =>
      Number.isInteger(rule.priority) &&
      rule.priority >= rulePriorityMin &&
      rule.priority <= rulePriorityMax &&
      rule.conditions.length > 0 &&
      new Set(rule.conditions.map((condition) => condition.key)).size === rule.conditions.length &&
      rule.conditions.every((condition) => condition.pattern.trim() && condition.pattern.trim().length <= limit(condition.key)),
  ),
)

const spare = (rule: Draft) => labels.value.find((item) => !rule.conditions.some((condition) => condition.key === item.key))?.key

function add() {
  const key = labels.value[0]?.key
  if (key) rules.value = [...rules.value, { priority: 100, conditions: [{ key, pattern: '' }] }]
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
        <div v-for="(condition, position) in rule.conditions" :key="position" class="flex items-center gap-2">
          <span class="w-8 shrink-0 text-right text-xs text-muted-foreground">{{ position ? t('project.and') : t('project.when') }}</span>
          <Choice v-model="condition.key" class="h-8 w-32" :options="options" :label="t('project.label')" :disabled="!writable" />
          <span class="text-muted-foreground">=</span>
          <Input v-model="condition.pattern" class="h-8 flex-1 font-mono" :maxlength="limit(condition.key)" :placeholder="t('project.pattern')" :disabled="!writable" />
          <Button v-if="writable && rule.conditions.length > 1" variant="ghost" size="icon-xs" class="text-muted-foreground" :aria-label="t('ui.remove')" @click="rule.conditions = rule.conditions.filter((_item, other) => other !== position)">
            <X />
          </Button>
        </div>
        <Button v-if="writable && spare(rule)" variant="link" size="xs" class="h-auto w-fit px-0 font-normal" @click="rule.conditions = [...rule.conditions, { key: spare(rule)!, pattern: '' }]">
          <Plus />
          {{ t('project.condition') }}
        </Button>
      </li>
    </ol>
    <p v-else class="py-6 text-center text-muted-foreground">
      {{ t('project.unruled') }}
    </p>
    <Button v-if="writable && options.length" variant="outline" size="sm" class="w-fit font-normal" @click="add">
      <Plus class="text-muted-foreground" />
      {{ t('project.add') }}
    </Button>
  </Panel>
</template>
