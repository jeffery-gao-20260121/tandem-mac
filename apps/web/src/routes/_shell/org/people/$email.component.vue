<script setup lang="ts">
import { ArrowLeft } from '@lucide/vue'
import { Page, Tag } from '@tandem/components'
import { Button } from '@tandem/shadcn/components/button'
import { getRouteApi, Link } from '@tanstack/vue-router'
import { useI18n } from 'vue-i18n'
import Range from '../../../../components/Range.vue'
import Usage from '../../../../components/Usage.vue'
import { useNamespaces } from '../../../../namespaces'
import { useCrumb } from '../../-components/menu'

const route = getRouteApi('/_shell/org/people/$email')
const search = route.useSearch()
const navigate = route.useNavigate()
const update = (patch: Partial<typeof search.value>) => navigate({ search: (prev) => ({ ...prev, ...patch }), replace: true })

const params = route.useParams()
const { t } = useI18n()
const { trail } = useNamespaces()

useCrumb('林晓')
</script>

<template>
  <Page title="林晓" :description="`${trail('rd/app')} · ${params.email}@example.com`">
    <template #actions>
      <Tag>{{ t('person.readonly') }}</Tag>
      <Button variant="ghost" size="sm" class="font-normal" as-child>
        <Link to="/org/people">
          <ArrowLeft />
          {{ t('person.back') }}
        </Link>
      </Button>
      <Range :model-value="search.range" @update:model-value="(range) => update({ range })" />
    </template>

    <Usage :range="search.range" />
  </Page>
</template>
