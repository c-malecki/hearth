<script setup lang="ts">
// The House view's dialogs, opened through usePlaceActions.
import AddPlaceDialog from '@/features/places/AddPlaceDialog.vue'
import EditPlaceDialog from '@/features/places/EditPlaceDialog.vue'
import SplitEditor from '@/features/places/SplitEditor.vue'
import { usePlaces } from '@/stores/places'
import ItemDialog from './ItemDialog.vue'
import { adding, editing, editingItem, editingLayout, usePlaceActions } from './usePlaceActions'

const places = usePlaces()
const { open } = usePlaceActions()
// Always show the latest version of the place (the store reloads after each change).
const fresh = <T extends { id: number }>(p: T | null) => (p ? (places.get(p.id) ?? p) : null)
</script>

<template>
  <add-place-dialog
    v-if="adding"
    :parent="adding.parent"
    :kind="adding.kind"
    @close="adding = null"
    @added="(p) => ((adding = null), open(p.id))"
  />
  <edit-place-dialog v-if="editing" :place="fresh(editing)!" @close="editing = null" />
  <split-editor v-if="editingLayout" :place="fresh(editingLayout)!" @close="editingLayout = null" />
  <item-dialog v-if="editingItem" :key="editingItem.id" :item="editingItem" @close="editingItem = null" />
</template>
