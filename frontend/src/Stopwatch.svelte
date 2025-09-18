<!-- src/Stopwatch.svelte -->
<script>
  import { stopwatch } from "./stores";
  import { onMount } from "svelte";
  import { getStopwatch, controlStopwatch } from "./services";

  let local = { running:false, startMs:0, elapsedMs:0 };

  const tick = () => {
    // update derived display every 100ms if running
    if (local.running) {
      const nowMs = Date.now();
      local.displayMs = local.elapsedMs + (nowMs - local.startMs);
    } else {
      local.displayMs = local.elapsedMs;
    }
  };

  let timer;
  onMount(async () => {
    // initial load already done in App, but fetch to be safe
    try {
      const s = await getStopwatch();
      stopwatch.set(s);
    } catch (e) {}
    // subscribe store
    const unsub = stopwatch.subscribe(v => {
      local = { ...v };
      if (!local.displayMs) local.displayMs = local.elapsedMs;
    });
    timer = setInterval(() => { tick(); }, 100);
    return () => { unsub(); clearInterval(timer); }
  });

  function formatMs(ms) {
    const t = Number(ms) || 0;
    const hours = Math.floor(t / 3600000);
    const minutes = Math.floor((t % 3600000) / 60000);
    const seconds = Math.floor((t % 60000) / 1000);
    const centis = Math.floor((t % 1000) / 10);
    return `${hours.toString().padStart(2,'0')}:${minutes.toString().padStart(2,'0')}:${seconds.toString().padStart(2,'0')}.${centis.toString().padStart(2,'0')}`
  }

  async function op(name) {
    try {
      const s = await controlStopwatch(name);
      stopwatch.set(s);
    } catch (e) {
      console.error("stopwatch op failed:", e);
      alert("Stopwatch operation failed");
    }
  }
</script>

<style>
  .stop { color: #777;text-align:center; }
  .display { color:#777;font-size:1.6rem; font-weight:600; }
  .controls {color: #777; display:flex; gap:0.5rem; justify-content:center; margin-top:0.8rem; }
  button { padding:0.45rem 0.8rem; border-radius:6px; border:0; cursor:pointer; box-shadow:0 2px 8px rgba(0,0,0,0.06) }
</style>

<div class="stop">
  <div><small>Stopwatch</small></div>
  <div class="display">{formatMs(local.displayMs)}</div>
  <div class="controls">
    {#if !local.running}
      <button on:click={() => op('start')}>Start</button>
      <button on:click={() => op('reset')}>Reset</button>
    {:else}
      <button on:click={() => op('stop')}>Stop</button>
      <button on:click={() => op('reset')}>Reset</button>
    {/if}
  </div>
</div>
