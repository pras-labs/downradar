<script setup lang="ts">
import type { Vendor } from '~/types/api'

defineProps<{
  vendor: Vendor
  to: string
  mark: { label: string; cls: string } | null
  isPrivate: boolean
}>()
</script>

<template>
  <!-- The star is a sibling of the link, not inside it: a button nested in an
       anchor is invalid and a click on it would also follow the card. -->
  <div class="relative">
    <NuxtLink
      :to="to"
      class="card h-full bg-base-100 border border-base-300 hover:border-primary transition-colors"
    >
      <div class="card-body p-4">
        <div class="flex items-start gap-3">
          <VendorLogo :src="vendor.logoUrl" :name="vendor.name" :size="40" />
          <div class="min-w-0 flex-1">
            <div class="flex items-center justify-between gap-2">
              <h2 class="text-lg font-semibold leading-snug">{{ vendor.name }}</h2>
              <span class="flex shrink-0 items-center gap-1.5">
                <span v-if="mark" role="img" :aria-label="mark.label" :title="mark.label">
                  <BellIcon class="h-4 w-4" :class="mark.cls" />
                </span>
                <StatusBadge :status="vendor.status" size="sm" />
              </span>
            </div>
            <p class="flex items-center gap-1.5 text-xs opacity-60">
              <span>{{ vendor.category || 'service' }}</span>
              <span
                v-if="isPrivate"
                class="badge badge-ghost badge-sm"
                title="Private: only you can see this one."
              >
                private
              </span>
            </p>
          </div>
        </div>

        <div
          class="mt-3 flex flex-wrap items-center justify-between gap-x-2 gap-y-1 pr-8 text-xs opacity-60"
        >
          <span>{{ vendor.components }} components</span>
          <span>
            <LiveAgo :at="vendor.changedAt" /> in this state &middot; checked
            <LiveAgo :at="vendor.lastPolledAt" />
          </span>
        </div>
      </div>
    </NuxtLink>
    <FavouriteButton :slug="vendor.slug" :name="vendor.name" class="absolute bottom-2 right-2" />
  </div>
</template>
