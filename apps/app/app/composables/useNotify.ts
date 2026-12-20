// SPDX-License-Identifier: Apache-2.0

import { toast } from 'vue-sonner'

/** The visible result of a change: a toast with the text, or with the message of the error code. */
export function useNotify() {
  const { t } = useI18n()
  return {
    success(text: string) {
      toast.success(text)
    },
    error(text: string) {
      toast.error(text)
    },
    failure(error: unknown) {
      toast.error(t(describeFailure(error).messageKey))
    },
  }
}
