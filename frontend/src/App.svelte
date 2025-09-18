<script>
  import { onMount, onDestroy } from "svelte";
  import Clock from "./Clock.svelte";
  import Alarms from "./Alarms.svelte";
  import Stopwatch from "./Stopwatch.svelte";
  import AlarmPopup from "./AlarmPopup.svelte";
  import { now, alarms, stopwatch } from "./stores";
  import { getAlarms, getStopwatch } from "./services";

  let ws;
  let activeAlarms = []; // popups

  async function initData() {
    try { alarms.set(await getAlarms()); } 
    catch (e) { console.error("load alarms:", e); }

    try { stopwatch.set(await getStopwatch()); } 
    catch (e) { console.error("load stopwatch:", e); }
  }

  function dismissAlarm(id) {
    activeAlarms = activeAlarms.filter(a => a.id !== id);
  }

  function setupWS() {
    ws = new WebSocket("ws://localhost:8080/ws");
    ws.onopen = () => console.log("ws open");

    ws.onmessage = (ev) => {
      
      try {
        const msg = JSON.parse(ev.data);
        // console.log("ws parsed:", msg);
        if (msg.type === "time") now.set(msg.data);
        else if (msg.type === "alarm") {
          // Update local alarms list
          alarms.update(list => list.find(x => x.id === msg.data.id) ? list : [...list, msg.data]);

          // Show popup
          console.log("Alarm triggered:", activeAlarms, msg.data);
          activeAlarms = [...activeAlarms, msg.data];
        }
        else if (msg.type === "stopwatch") stopwatch.set(msg.data);
      } catch (e) { console.error("ws message parse error:", e); }
    };

    ws.onclose = () => console.log("ws closed");
    ws.onerror = (e) => console.error("ws error", e);
  }

  onMount(() => {
    initData();
    setupWS();
  });

  onDestroy(() => {
    if (ws) ws.close();
  });
</script>

<main>
  <header>
    <h1>Digital Clock — Alarms & Stopwatch</h1>
    <div>Local server: <small>{location.host}</small></div>
  </header>

  <div class="grid">
    <div class="card"><Clock /></div>
    <div class="card"><Stopwatch /></div>
    <div class="card" style="grid-column: 1 / -1;"><Alarms /></div>
  </div>

  {#each activeAlarms as a (a.id)}
    <AlarmPopup label={a.label} on:close={() => dismissAlarm(a.id)} />
  {/each}
</main>

<style>
  main { max-width: 900px; margin: 2rem auto; font-family: system-ui,-apple-system,"Segoe UI",Roboto,"Helvetica Neue",Arial; }
  header { display: flex; justify-content: space-between; align-items: center; gap: 1rem; }
  h1 { margin: 0; font-size: 1.6rem; }
  .grid { display: grid; grid-template-columns: 1fr 1fr; gap: 1rem; margin-top: 1rem; }
  @media (max-width: 800px) { .grid { grid-template-columns: 1fr; } }
  .card { background: #fff; padding: 1rem; border-radius: 8px; box-shadow: 0 6px 18px rgba(10, 10, 10, 0.06); }
</style>
