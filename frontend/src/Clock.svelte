<!-- src/Clock.svelte -->
<script>
  import { now } from "./stores";
  import { derived } from "svelte/store";

  // derived Date object for easier formatting
  const dt = derived(now, $now => new Date($now));

  function fmtTime(d) {
    if (!d) return "";
    return d.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", second: "2-digit" });
  }
    function fmtDate(d) {
    if (!d) return "";
    return d.toLocaleDateString();
  }
</script>

<style>
  .clock { text-align:center; }
  .time { font-size: 3rem; color: #777;font-weight:600; letter-spacing:0.02em; }
  .date { color:#666; margin-top: 0.3rem; }
</style>

<div class="clock">
  <div class="time">{#if $dt}{fmtTime($dt)}{:else}--:--:--{/if}</div>
  <div class="date">{#if $dt}{fmtDate($dt)}{/if}</div>
</div>
