// The things you can do to a place from the House view's cards and windows: add something inside
// it, edit its details or layout, give it a template, remove it. The dialogs live once in
// HouseDialogs.vue and open from this shared state, so every card and window behaves the same.
import { useDialog, useMessage } from 'naive-ui'
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { ApiError, errorText } from '@/api/client'
import type { Item, Place, PlaceKind } from '@/api/types'
import { placeHref } from '@/features/places/links'
import { kindLabels, usePlaces } from '@/stores/places'

/** The open dialog, if any. */
export const adding = ref<{ parent: Place | null; kind: PlaceKind } | null>(null)
export const editing = ref<Place | null>(null)
export const editingLayout = ref<Place | null>(null)
export const editingItem = ref<Item | null>(null)
/** The container or spot being put down on the map: its outline follows the pointer. */
export const placing = ref<number | null>(null)
/** Arrange mode: furniture on the map can be dragged and turned. */
export const arranging = ref(false)

/** What an "add" button says for adding a kind inside a place. */
export function addLabel(parent: Place | null, k: PlaceKind): string {
  if (k === 'level') return parent ? 'Floor' : 'Area'
  return kindLabels[k]
}

export function usePlaceActions() {
  const places = usePlaces()
  const router = useRouter()
  const message = useMessage()
  const dialog = useDialog()

  function open(id: number | null | undefined) {
    router.push(placeHref(id))
  }

  /** Closes a place's window: back to its parent. When you came from the parent, this is the
   * browser's Back, so Esc, the close button and Back all do the same thing. */
  function up(place: Place) {
    const to = placeHref(place.parentId)
    if ((window.history.state as { back?: string } | null)?.back === to) router.back()
    else router.push(to)
  }

  function useTemplate(place: Place, key: string) {
    const t = places.templates.find((x) => x.key === key)
    dialog.warning({
      title: `Make ${place.name} a ${t?.name.toLowerCase()}?`,
      content:
        'The layout is replaced by the template’s. Anything in the current compartments is moved into ' +
        `${place.name} itself, so nothing is lost.`,
      positiveText: 'Replace the layout',
      negativeText: 'Cancel',
      onPositiveClick: async () => {
        try {
          const res = await places.applyTemplate(place.id, key)
          message.success(res.moved ? `Done. ${res.moved} things moved into ${place.name}.` : 'Done')
        } catch (e) {
          message.error(errorText(e))
        }
      },
    })
  }

  async function remove(place: Place, withContents = false) {
    const up = place.parentId
    try {
      await places.remove(place.id, withContents)
      message.success(`Removed ${place.name}`)
      router.replace(placeHref(up))
    } catch (e) {
      if (e instanceof ApiError && e.code === 'conflict') {
        dialog.error({
          title: `Remove everything in ${place.name}?`,
          content: `${e.message}. Removing it removes all of that too.`,
          positiveText: 'Remove everything',
          negativeText: 'Cancel',
          onPositiveClick: () => remove(place, true),
        })
      } else {
        message.error(errorText(e))
      }
    }
  }

  function confirmRemove(place: Place) {
    const parent = places.get(place.parentId)
    dialog.warning({
      title: `Remove ${place.name}?`,
      content:
        place.kind === 'compartment'
          ? `It's taken out of ${parent?.name}'s layout. Anything in it moves into ${parent?.name}.`
          : 'This can’t be undone.',
      positiveText: 'Remove',
      negativeText: 'Cancel',
      onPositiveClick: () => remove(place),
    })
  }

  /** Whether a place can stand on a map: a container or spot whose level has a floor plan. */
  function mappable(p: Place | undefined): boolean {
    return !!p && (p.kind === 'container' || p.kind === 'spot') && !!places.levelOf(p.id)?.geometry
  }

  /** Starts putting a container or spot down on its level's map. */
  function place(p: Place) {
    if (!mappable(p)) return
    const level = places.levelOf(p.id)
    if (level && !places.path(Number(router.currentRoute.value.params.id)).some((x) => x.id === level.id))
      router.push(placeHref(p.id))
    placing.value = p.id
  }

  return {
    open,
    mappable,
    place,
    up,
    add: (parent: Place | null, kind: PlaceKind) => (adding.value = { parent, kind }),
    edit: (p: Place) => (editing.value = p),
    editLayout: (p: Place) => (editingLayout.value = p),
    editPlan: (level: Place) => router.push(`${placeHref(level.id)}/plan`),
    useTemplate,
    confirmRemove,
  }
}
