<script setup lang="ts">
import { ArrowLeft } from '@lucide/vue'
import { Page, Tag } from '@tandem/components'
import { Button } from '@tandem/shadcn/components/button'
import { getRouteApi, Link } from '@tanstack/vue-router'
import { useI18n } from 'vue-i18n'
import { useCrumb } from '../../-components'
import { Range, Usage } from '../../../../components'
import { useNamespaces } from '../../../../composables'

const route = getRouteApi('/_shell/org/people/$email')
const search = route.useSearch()
const navigate = route.useNavigate()
const update = (patch: Partial<typeof search.value>) => navigate({ search: (prev) => ({ ...prev, ...patch }), replace: true })

const params = route.useParams()
const { t } = useI18n()
const { trail } = useNamespaces()

useCrumb('Lin Xiao')
</script>

<template>
  <Page title="Lin Xiao" :description="`${trail('rd/app')} · ${params.email}@example.com`">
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
