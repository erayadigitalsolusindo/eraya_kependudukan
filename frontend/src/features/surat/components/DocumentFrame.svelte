<script lang="ts">
  // Menampilkan dokumen surat (HTML lengkap) dalam iframe tersandbox: tanpa script, hanya boleh mencetak.
  let { dokumen, height = '70vh', title = '' }: { dokumen: string; height?: string; title?: string } = $props();
  let frame: HTMLIFrameElement | undefined;

  export function print() {
    frame?.contentWindow?.focus();
    frame?.contentWindow?.print();
  }
</script>

<iframe
  bind:this={frame}
  srcdoc={dokumen}
  sandbox="allow-same-origin allow-modals"
  {title}
  class="w-full rounded border border-gray-300 bg-white shadow-sm"
  style="height: {height}"
></iframe>
