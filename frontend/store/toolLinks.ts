import { defineStore } from "pinia";
import { computed, ref } from "vue";
import request from "../api/request";

export type ToolLink = { id: string; name: string; url: string };

// Custom links of the sidebar's 工具 group. The server validates every link; the
// http(s) filter below is a second guard so nothing else can ever reach an <a href>.
export const safeToolUrl = (url: string) => /^https?:\/\/[^\s]+$/i.test(url);

export const useToolLinksStore = defineStore("toolLinks", () => {
  const items = ref<ToolLink[]>([]);
  const loaded = ref(false);
  const safeItems = computed(() => items.value.filter((x) => x.name && safeToolUrl(x.url)));

  function apply(data: any) {
    items.value = Array.isArray(data?.items) ? data.items : [];
    loaded.value = true;
  }
  async function load() {
    try {
      const r: any = await request.get("/standalone/tool-links");
      apply(r.data);
    } catch {
      /* keep the last known list; the menu simply stays as it was */
    }
  }
  async function save(next: Array<{ id?: string; name: string; url: string }>) {
    const r: any = await request.put("/standalone/tool-links", { items: next });
    apply(r.data);
  }
  function reset() {
    items.value = [];
    loaded.value = false;
  }
  return { items, loaded, safeItems, load, save, reset };
});
