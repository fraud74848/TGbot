<template>
  <img
    v-if="src"
    class="mi-img"
    :src="src"
    alt=""
    referrerpolicy="no-referrer"
    :style="size ? { fontSize: size + 'px' } : undefined"
    @error="failed = src"
  />
  <el-icon v-else :size="size || undefined"><component :is="icon" /></el-icon>
</template>

<script setup lang="ts">
import { computed, ref } from "vue";
import { safeToolIcon } from "../store/toolLinks";

// A menu icon: the custom picture when one is set (and loads), otherwise the built-in icon.
// Classes from the parent (menu-icon, tab-icon ...) land on whichever element is rendered, and the
// picture is sized with `em` so it follows the same font-size as the built-in icon would.
const props = defineProps<{ custom?: string; icon: any; size?: number }>();
const failed = ref("");
const src = computed(() => (props.custom && safeToolIcon(props.custom) && props.custom !== failed.value ? props.custom : ""));
</script>

<style scoped>
.mi-img {
  width: 1em;
  height: 1em;
  object-fit: contain;
  border-radius: 0.2em;
  flex: none;
  vertical-align: middle;
}
</style>
