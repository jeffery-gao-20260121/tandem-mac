<script setup lang="ts">
import { Plus } from '@lucide/vue'
import { Page, Panel } from '@tandem/components'
import { usePlaceholder } from '@tandem/composables'
import { useListSystemKeys, useRevokeSystemKey } from '@tandem/queries/api'
import { Button } from '@tandem/shadcn/components/button'
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { KeyDialog, Keys } from '../../../components'

const { t } = useI18n()

const { data: keys, isPending, error } = useListSystemKeys()
const { mutate: revoke } = useRevokeSystemKey()

const placeholder = usePlaceholder({ isPending, error }, () => t('keys.empty'))
const creating = ref(false)
</script>

<template>
  <Page :title="t('shell.pages.system.keys')" :description="t('keys.about.system')">
    <template #actions>
      <Button size="sm" @click="creating = true">
        <Plus />
        {{ t('keys.create') }}
      </Button>
    </template>

    <Panel :title="t('keys.list')" flush>
      <Keys level="system" :keys="keys ?? []" :placeholder="placeholder" @revoke="(key) => revoke({ id: key.id })" />
    </Panel>
    <KeyDialog v-model:open="creating" level="system" />
  </Page>
</template>
