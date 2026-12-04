<script setup lang="ts">
import { Plus } from '@lucide/vue'
import { Page, Panel } from '@tandem/components'
import { useRevokeMyKey } from '@tandem/queries/api'
import { Button } from '@tandem/shadcn/components/button'
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { KeyDialog, Keys, Personal } from '../../../components'

const { t } = useI18n()

const { mutate: revoke } = useRevokeMyKey()

const creating = ref(false)
</script>

<template>
  <Page :title="t('shell.pages.me.keys')" :description="t('keys.about.user')">
    <template #actions>
      <Personal v-slot="{ disabled }">
        <Button size="sm" :disabled="disabled" @click="creating = true">
          <Plus />
          {{ t('keys.create') }}
        </Button>
      </Personal>
    </template>

    <Panel :title="t('keys.list')" flush>
      <Keys level="user" :placeholder="t('keys.empty')" @revoke="(key) => revoke({ id: key.id })" />
    </Panel>
    <KeyDialog v-model:open="creating" level="user" />
  </Page>
</template>
