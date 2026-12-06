<script lang="ts">
// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { defineComponent, Fragment, h, inject, type PropType } from 'vue'

import { lineTokens, OPERATOR_TOKENS, type OptionalKey } from './operator'

/**
 * One line of an optional operator field. In the browser it renders its slot. In the prerender
 * it writes the slot between the BEGIN and END token of the field, with nothing in between, so
 * the server's operator.Fill removes the whole line when the field is empty and leaves no gap.
 * A render function, because a template formatter would put whitespace next to the tokens.
 * The slot is a single element or an inline run that starts and ends without whitespace.
 */
export default defineComponent({
  name: 'OperatorLine',
  props: { field: { type: String as PropType<OptionalKey>, required: true } },
  setup(props, { slots }) {
    const tokens = inject(OPERATOR_TOKENS, false)
    return () => {
      const body = slots.default?.()
      if (!tokens) return body
      const { begin, end } = lineTokens(props.field)
      // The body is spread, so no fragment marker sits between a token and the markup.
      return h(Fragment, [begin, ...(body ?? []), end])
    }
  },
})
</script>
