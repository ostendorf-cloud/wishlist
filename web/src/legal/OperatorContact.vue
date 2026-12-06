<script lang="ts">
// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { defineComponent, h, inject, type PropType, type VNodeChild } from 'vue'

import OperatorLine from './OperatorLine.vue'
import { OPERATOR_TOKENS, phoneHref, type Operator } from './operator'

const LINK_CLASS = 'text-accent-text hover:underline'

/**
 * The phone and email of the operator. A prerendered page writes the values as plain text,
 * because a token never sits in an attribute and so cannot make a tel: or mailto: link. The
 * browser renders the links. A render function, because the optional phone line must touch its
 * tokens, and a template formatter would put whitespace there.
 */
export default defineComponent({
  name: 'OperatorContact',
  props: {
    operator: { type: Object as PropType<Operator>, required: true },
    locale: { type: String as PropType<'de' | 'en'>, required: true },
  },
  setup(props) {
    const tokens = inject(OPERATOR_TOKENS, false)
    return () => {
      const { phone, email } = props.operator
      const de = props.locale === 'de'
      const tel = phone ? phoneHref(phone) : undefined

      const children: VNodeChild[] = []
      if (phone) {
        const value = tokens || !tel ? phone : h('a', { class: LINK_CLASS, href: tel }, phone)
        const label = de ? 'Telefon: ' : 'Phone: '
        children.push(h(OperatorLine, { field: 'phone' }, () => [label, value, h('br')]))
      }
      children.push(
        de ? 'E-Mail: ' : 'Email: ',
        tokens ? email : h('a', { class: LINK_CLASS, href: `mailto:${email}` }, email),
      )
      return h('p', children)
    }
  },
})
</script>
