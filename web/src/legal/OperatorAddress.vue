<script lang="ts">
// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { defineComponent, h, type PropType } from 'vue'

import OperatorLine from './OperatorLine.vue'
import type { Operator } from './operator'

/**
 * The name and address of the operator. A render function, because the optional country line
 * must touch its tokens in the prerender, and a template formatter would put whitespace there.
 */
export default defineComponent({
  name: 'OperatorAddress',
  props: { operator: { type: Object as PropType<Operator>, required: true } },
  setup(props) {
    return () => {
      const { name, street, postalCode, city, country } = props.operator
      return h('p', [
        name,
        h('br'),
        street,
        h('br'),
        `${postalCode} ${city}`,
        country ? h(OperatorLine, { field: 'country' }, () => [h('br'), country]) : null,
      ])
    }
  },
})
</script>
