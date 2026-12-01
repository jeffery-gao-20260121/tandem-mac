import { download } from '@tandem/common'
import { org } from '@tandem/queries'
import { useMutation } from '@tanstack/vue-query'

export function useExport() {
  return useMutation({
    ...org.export(),
    onSuccess: (file) => download(file.filename, file.csv),
  })
}
