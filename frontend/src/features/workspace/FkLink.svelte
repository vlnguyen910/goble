<script lang="ts">
  let { label, title, pressed = false, onclick }: { label: string; title: string; pressed?: boolean; onclick: () => void } =
    $props();
</script>

<button
  type="button"
  aria-pressed={pressed}
  {title}
  class="bg-fk-surface text-fk aria-pressed:bg-fk aria-pressed:text-crust focus-visible:outline-ring max-w-full cursor-pointer truncate rounded-[4px] px-1.5 py-[3px] font-mono text-xs font-medium underline underline-offset-3 focus-visible:outline-2"
  {onclick}>{label} ↗</button
>
