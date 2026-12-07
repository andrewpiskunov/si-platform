<script lang="ts">
  let {
    source,
    concealed = false,
    onready = () => {},
    onerror = () => {}
  }: { source: string; concealed?: boolean; onready?: () => void; onerror?: () => void } = $props();
  let document = $state('');
  const policy =
    "default-src 'none'; style-src 'unsafe-inline'; img-src data:; font-src data:; media-src data:; base-uri 'none'; form-action 'none'";
  $effect(() => {
    const url = source;
    const controller = new AbortController();
    document = '';
    void fetch(url, { credentials: 'same-origin', signal: controller.signal })
      .then(async (response) => {
        if (!response.ok) throw new Error('HTML unavailable');
        const body = await response.text();
        if (controller.signal.aborted) return;
        if (new TextEncoder().encode(body).length > 2 * 1024 * 1024 + 1024)
          throw new Error('HTML too large');
        document = `<!doctype html><meta charset="utf-8"><meta http-equiv="Content-Security-Policy" content="${policy}">${body}`;
      })
      .catch(() => {
        if (!controller.signal.aborted) onerror();
      });
    return () => controller.abort();
  });
</script>

{#if document}<iframe
    title="HTML-фрагмент вопроса"
    sandbox=""
    referrerpolicy="no-referrer"
    srcdoc={document}
    onload={onready}
    style="width:100%;height:clamp(280px,55vh,640px);border:0;background:white"
    style:visibility={concealed ? 'hidden' : 'visible'}
  ></iframe>{/if}
