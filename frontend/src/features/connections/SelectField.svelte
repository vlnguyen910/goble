<script lang="ts">
  import { Label } from "$lib/components/ui/label";
  import * as Select from "$lib/components/ui/select";

  type Props = {
    id: string;
    label: string;
    options: { value: string; label: string }[];
    value: string;
    placeholder?: string;
    onchange: (value: string) => void;
  };

  let { id, label, options, value, placeholder = "", onchange }: Props = $props();

  const current = $derived(options.find((o) => o.value === value)?.label ?? (value || placeholder));
</script>

<div class="flex flex-col gap-1.5">
  <Label for={id} class="text-subtext text-[15px]">{label}</Label>
  <Select.Root type="single" bind:value={() => value, onchange}>
    <Select.Trigger {id} class="bg-card dark:bg-card w-full px-4 font-mono text-base data-[size=default]:h-[54px]">
      <span class={value ? "" : "text-muted-foreground"}>{current}</span>
    </Select.Trigger>
    <Select.Content>
      {#each options as option (option.value)}
        <Select.Item value={option.value} label={option.label} />
      {/each}
    </Select.Content>
  </Select.Root>
</div>
