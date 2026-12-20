<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { encode } from 'uqr'

// A QR code as an SVG of squares. The page draws the matrix itself, so no markup is injected. The code
// keeps a white ground and black squares in every theme, because a scanner needs the contrast.
const props = defineProps<{ value: string; label: string }>()

const border = 2
const matrix = computed(() => encode(props.value, { ecc: 'M', border: 0 }).data)
const size = computed(() => matrix.value.length)
const squares = computed(() => {
  const out: { x: number; y: number }[] = []
  matrix.value.forEach((row, y) => row.forEach((dark, x) => dark && out.push({ x, y })))
  return out
})
</script>

<template>
  <svg
    role="img"
    :aria-label="label"
    :viewBox="`${-border} ${-border} ${size + border * 2} ${size + border * 2}`"
    class="size-48 max-w-full rounded-md border"
    shape-rendering="crispEdges"
  >
    <rect
      :x="-border"
      :y="-border"
      :width="size + border * 2"
      :height="size + border * 2"
      class="fill-(--qr-light)"
    />
    <rect
      v-for="s in squares"
      :key="`${s.x}-${s.y}`"
      :x="s.x"
      :y="s.y"
      width="1"
      height="1"
      class="fill-(--qr-dark)"
    />
  </svg>
</template>
