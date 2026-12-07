const KEY = 'downradar:favourites'

// The services a visitor starred, kept in this browser only. The catalogue is
// rendered on the server and cached for everyone, so nothing here can be in that
// HTML: the list is read after the page is up, the same way the alert bells are,
// and a star is simply absent until then.
export function useFavourites() {
  const slugs = useState<string[]>('favourites:slugs', () => [])
  const ready = useState<boolean>('favourites:ready', () => false)

  function read(): string[] {
    try {
      const parsed = JSON.parse(localStorage.getItem(KEY) ?? '[]')
      return Array.isArray(parsed) ? parsed.filter((s): s is string => typeof s === 'string') : []
    } catch {
      // Storage that is blocked or holds something else is the same as no stars.
      return []
    }
  }

  function write(next: string[]) {
    slugs.value = next
    try {
      localStorage.setItem(KEY, JSON.stringify(next))
    } catch {
      // Private browsing may refuse the write; the stars last until the page closes.
    }
  }

  // Call from onMounted. Safe to call from several components: only the first
  // one registers the listener that follows a change made in another tab.
  function load() {
    if (ready.value) return
    slugs.value = read()
    ready.value = true
    if (!import.meta.client) return
    const w = window as Window & { __favouritesListening?: boolean }
    if (w.__favouritesListening) return
    w.__favouritesListening = true
    window.addEventListener('storage', (e) => {
      if (e.key === KEY) slugs.value = read()
    })
  }

  const set = computed(() => new Set(slugs.value))
  const has = (slug: string) => set.value.has(slug)

  function toggle(slug: string) {
    // Re-read first, so a star added in another tab is not overwritten.
    const current = read()
    write(current.includes(slug) ? current.filter((s) => s !== slug) : [...current, slug])
  }

  return { slugs, ready, set, has, toggle, load }
}
