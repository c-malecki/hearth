<script setup lang="ts">
// The providers every page needs (theme, messages, dialogs) and the "who's using this?" picker,
// which appears until someone is picked on client-app pages (from cut 2). The dashboard knows who's
// using it from the signed-in session instead.
import { NConfigProvider, NDialogProvider, NGlobalStyle, NMessageProvider } from 'naive-ui'
import { computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import WhoPicker from '@/features/people/WhoPicker.vue'
import { usePeople } from '@/stores/people'
import { naiveTheme, themeOverrides } from './app/theme'

const people = usePeople()
const route = useRoute()
onMounted(() => people.load().catch(() => {}))

const needWho = computed(() => !!route.meta.client && people.loaded && !people.me)
</script>

<template>
  <n-config-provider :theme="naiveTheme" :theme-overrides="themeOverrides">
    <n-global-style />
    <n-message-provider>
      <n-dialog-provider>
        <router-view />
        <who-picker v-if="needWho" />
      </n-dialog-provider>
    </n-message-provider>
  </n-config-provider>
</template>
