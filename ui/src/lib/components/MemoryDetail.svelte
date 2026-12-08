<script lang="ts">
  import type { Memory } from '#lib/gen/engram_pb.js';
  import { timestampDate } from '@bufbuild/protobuf/wkt';
  import { ConnectError, Code } from '@connectrpc/connect';
  import { Badge } from '#lib/components/ui/badge/index.js';
  import { Button } from '#lib/components/ui/button/index.js';
  import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';
  import { ScrollArea } from '#lib/components/ui/scroll-area/index.js';
  import * as Tabs from '#lib/components/ui/tabs/index.js';
  import { toast } from 'svelte-sonner';
  import { relativeTime, fullTimestamp } from '#lib/time.js';
  import { memoryStateWords } from '#lib/memorystate.js';
  import { renderMarkdown } from '#lib/markdown.js';
  import CopyIcon from '@lucide/svelte/icons/copy';
  import EllipsisVerticalIcon from '@lucide/svelte/icons/ellipsis-vertical';
  import PencilIcon from '@lucide/svelte/icons/pencil';
  import Trash2Icon from '@lucide/svelte/icons/trash-2';
  import ShareIcon from '@lucide/svelte/icons/share';
  let {
    memory,
    loading,
    error,
    onedit,
    ondelete,
    onshare,
    onselect
  }: {
    memory: Memory | undefined;
    loading: boolean;
    error: unknown;
    onedit?: (id: string) => void;
    ondelete?: (id: string) => void;
    onshare?: (memory: Memory) => void;
    onselect?: (id: string) => void;
  } = $props();
  // D-05 rule fence (mechanical, not "parent omits callbacks") + visibility
  // gate on Share (locked D-07: private->shared is one-way, no unshare item).
  const isRule = $derived(memory?.category === 'rule');
  const isShared = $derived(memory?.visibility === 'shared');
  const showMenu = $derived(!!memory && !isRule && !!(onedit || ondelete || (onshare && !isShared)));
  const notFound = $derived(error instanceof ConnectError && error.code === Code.NotFound);
  const created = $derived(memory?.createdAt ? timestampDate(memory.createdAt) : undefined);
  const hasSummary = $derived(!!memory?.summary?.trim());
  const defaultTab = $derived(hasSummary ? 'summary' : 'content');
  const bodyHtml = $derived(memory ? renderMarkdown(memory.content) : '');
  // D-13/D-14: state words gate the State section; the schema chip is
  // unconditional (D-14 promises it for every record, including v0).
  const stateWords = $derived(memory ? memoryStateWords(memory) : []);
  // A pure successor record (supersedes a predecessor but carries none of
  // the four state words itself) still needs the section to list its
  // predecessor links, so the gate is words-present OR supersedes-present.
  const hasState = $derived(stateWords.length > 0 || (memory?.supersedes.length ?? 0) > 0);
  const closesInFuture = $derived(!!memory?.notAfter && timestampDate(memory.notAfter) > new Date());
  async function copy() {
    if (!memory) return;
    try {
      await navigator.clipboard.writeText(memory.content);
      toast.success('copied');
    } catch {
      // clipboard write can reject (denied permission, insecure context, lost focus);
      // surface it so the button never appears to silently do nothing.
      toast.error('copy failed');
    }
  }
</script>

<div class="w-[calc(360*var(--u))] shrink-0 border-l border-border flex flex-col min-h-0">
  {#if loading}
    <div class="p-3 text-muted-foreground">loading…</div>
  {:else if notFound}
    <div class="p-3 text-muted-foreground">record not found</div>
  {:else if error}
    <div class="p-3 text-cat-gotcha">failed to load record</div>
  {:else if !memory}
    <div class="p-3 text-muted-foreground">select a record</div>
  {:else}
    <div class="flex items-center gap-2 p-3 border-b border-border">
      <span class="cat-dot" style="background:var(--cat-{memory.category})"></span>
      <Badge variant="outline" class="text-[calc(10*var(--u))] uppercase" style="color:var(--cat-{memory.category})">{memory.category}</Badge>
      {#if created}<span class="text-[calc(11*var(--u))] text-muted-foreground" title={fullTimestamp(created)}>{relativeTime(created)}</span>{/if}
      <Button variant="outline" size="sm" class="ml-auto" aria-label="copy content" onclick={copy}><CopyIcon data-icon="inline-start" /> copy</Button>
      {#if showMenu}
        <DropdownMenu.Root>
          <DropdownMenu.Trigger>
            {#snippet child({ props })}
              <Button variant="ghost" size="icon-sm" aria-label="record actions" {...props}>
                <EllipsisVerticalIcon />
              </Button>
            {/snippet}
          </DropdownMenu.Trigger>
          <DropdownMenu.Content align="end">
            {#if onedit}
              <DropdownMenu.Item onSelect={() => memory && onedit?.(memory.id)}><PencilIcon /> Edit</DropdownMenu.Item>
            {/if}
            {#if ondelete}
              <DropdownMenu.Item variant="destructive" onSelect={() => memory && ondelete?.(memory.id)}><Trash2Icon /> Delete</DropdownMenu.Item>
            {/if}
            {#if onshare && !isShared}
              <DropdownMenu.Item onSelect={() => memory && onshare?.(memory)}><ShareIcon /> Share</DropdownMenu.Item>
            {/if}
          </DropdownMenu.Content>
        </DropdownMenu.Root>
      {/if}
    </div>
    <Tabs.Root value={defaultTab} class="flex-1 flex flex-col min-h-0">
      <Tabs.List class="mx-3 mt-2">
        <Tabs.Trigger value="summary">Summary</Tabs.Trigger>
        <Tabs.Trigger value="content">Content</Tabs.Trigger>
        <Tabs.Trigger value="meta">Meta</Tabs.Trigger>
      </Tabs.List>

      <Tabs.Content value="summary" class="p-3 min-h-0">
        {#if hasSummary}
          <div class="flex items-center justify-between mb-2">
            <span class="text-[calc(9.5*var(--u))] uppercase tracking-wide text-muted-foreground font-semibold">Summary</span>
            {#if memory.summarySource === 'auto'}
              <span class="inline-flex items-center gap-1 text-[calc(10*var(--u))] text-primary border border-primary/45 rounded-full px-2 py-0.5 bg-primary/10">✦ auto</span>
            {:else if memory.summarySource === 'client'}
              <span class="inline-flex items-center text-[calc(10*var(--u))] text-muted-foreground border border-border rounded-full px-2 py-0.5">authored</span>
            {/if}
          </div>
          <div class="text-[calc(13.5*var(--u))] leading-relaxed">{memory.summary}</div>
        {:else}
          <div class="text-[calc(12*var(--u))] text-muted-foreground">No summary — see Content.</div>
        {/if}
      </Tabs.Content>

      <Tabs.Content value="content" class="min-h-0 flex flex-col">
        <ScrollArea class="flex-1 min-h-0"><div class="markdown-body p-3 text-[calc(13*var(--u))] leading-relaxed">{@html bodyHtml}</div></ScrollArea>
      </Tabs.Content>

      <Tabs.Content value="meta" class="p-3 flex flex-col gap-2 min-h-0">
        <div class="text-[calc(11.5*var(--u))] font-mono break-all" title={memory.scope}>{memory.scope}</div>
        <div class="flex gap-1.5 flex-wrap text-[calc(10.5*var(--u))]">
          <span class="border border-border rounded px-1.5 py-0.5"><span class="text-muted-foreground">by</span> {memory.actor}</span>
          <span class="border border-border rounded px-1.5 py-0.5"><span class="text-muted-foreground">src</span> {memory.source}</span>
          <span class="border border-border rounded px-1.5 py-0.5"><span class="text-muted-foreground">vis</span> {memory.visibility}</span>
          <span class="border border-border rounded px-1.5 py-0.5"><span class="text-muted-foreground">schema</span> v{memory.schemaVersion ?? 0}</span>
        </div>
        <div class="flex gap-1.5 flex-wrap">
          {#each memory.tags as t (t)}<span class="px-1.5 rounded bg-muted font-mono text-[calc(10.5*var(--u))]">{t}</span>{/each}
        </div>
        {#if hasState}
          <div>
            <div class="text-[calc(9.5*var(--u))] uppercase tracking-wide text-muted-foreground font-semibold mb-1">State</div>
            <div class="flex flex-col gap-1 text-[calc(12*var(--u))]">
              {#if memory.archivedAt}
                <div>archived {fullTimestamp(timestampDate(memory.archivedAt))}</div>
              {/if}
              {#if memory.supersededBy}
                <div>
                  superseded by
                  <button type="button" class="text-primary underline underline-offset-2 break-all" onclick={() => onselect?.(memory.supersededBy!)}>{memory.supersededBy}</button>
                </div>
              {/if}
              {#if memory.supersedes.length > 0}
                <div>
                  supersedes
                  {#each memory.supersedes as predId (predId)}
                    <button type="button" class="text-primary underline underline-offset-2 break-all" onclick={() => onselect?.(predId)}>{predId}</button>
                  {/each}
                </div>
              {/if}
              {#if memory.notAfter && stateWords.includes('expired')}
                <div>expired {fullTimestamp(timestampDate(memory.notAfter))}</div>
              {/if}
              {#if memory.staleAt && stateWords.includes('stale')}
                <div>stale since {fullTimestamp(timestampDate(memory.staleAt))} · source {memory.staleReason}</div>
              {/if}
              {#if memory.notBefore && stateWords.includes('scheduled')}
                <div>not yet active — opens {fullTimestamp(timestampDate(memory.notBefore))}</div>
                {#if closesInFuture}
                  <div>closes {fullTimestamp(timestampDate(memory.notAfter!))}</div>
                {/if}
              {/if}
            </div>
          </div>
        {/if}
      </Tabs.Content>
    </Tabs.Root>
  {/if}
</div>

<style>
  /* {@html} output can't take Tailwind utilities, so style the rendered
     markdown via :global on the wrapper. Mirrors the visual-companion mockup. */
  .markdown-body :global(h1),
  .markdown-body :global(h2),
  .markdown-body :global(h3),
  .markdown-body :global(h4) { font-weight: 650; margin: 0.9em 0 0.4em; }
  .markdown-body :global(h3) { font-size: calc(13 * var(--u)); }
  .markdown-body :global(p) { margin: 0 0 0.7em; }
  .markdown-body :global(ul),
  .markdown-body :global(ol) { margin: 0 0 0.7em; padding-left: 1.3em; }
  .markdown-body :global(li) { margin: 0.2em 0; }
  .markdown-body :global(strong) { font-weight: 650; color: var(--foreground); }
  .markdown-body :global(code) { font-family: ui-monospace, Menlo, monospace; font-size: calc(11.5 * var(--u)); background: var(--accent); border-radius: 4px; padding: 1px 5px; }
  .markdown-body :global(pre) { background: var(--code-bg); border: 1px solid var(--border); border-radius: 8px; padding: 10px 11px; overflow: auto; margin: 0 0 0.7em; }
  .markdown-body :global(pre code) { background: none; padding: 0; font-size: calc(11.5 * var(--u)); line-height: 1.5; }
  .markdown-body :global(a) { color: var(--primary); text-decoration: underline; text-underline-offset: 2px; }
  .markdown-body :global(blockquote) { border-left: 3px solid var(--border); margin: 0 0 0.7em; padding-left: 0.8em; color: var(--muted-foreground); }
</style>
