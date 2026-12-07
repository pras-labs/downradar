<script setup lang="ts">
const props = defineProps<{ slug: string; name: string }>()

const favourites = useFavourites()
onMounted(() => favourites.load())

// Not drawn until the browser's own list has been read, so the server HTML and
// the first client render agree.
const starred = computed(() => favourites.has(props.slug))
</script>

<template>
  <button
    v-if="favourites.ready.value"
    type="button"
    class="btn btn-ghost btn-sm btn-square"
    :class="starred ? 'text-warning' : 'opacity-60 hover:opacity-100'"
    :aria-pressed="starred"
    :aria-label="`Favourite ${name}`"
    :title="starred ? 'Remove from favourites' : 'Add to favourites'"
    @click.stop.prevent="favourites.toggle(slug)"
  >
    <StarIcon class="h-4 w-4" :filled="starred" />
  </button>
</template>
