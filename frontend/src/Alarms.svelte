<!-- src/Alarms.svelte -->
<script>
    import { alarms } from "./stores";
    import { onMount } from "svelte";
    import {
        getAlarms,
        createAlarm,
        deleteAlarm,
        updateAlarm,
    } from "./services";

    let list = [];
    const unsub = alarms.subscribe(
        (v) => (list = v.slice().sort((a, b) => a.timeMs - b.timeMs)),
    );

    let label = "";
    let dtLocal = ""; // "YYYY-MM-DDThh:mm"




    function parseLocalToMs(local) {
        // local is like "2025-09-18T22:30"
        const t = Date.parse(local);
        return isNaN(t) ? null : t;
    }

    async function addAlarm() {
        const tms = parseLocalToMs(dtLocal);
        if (!tms) {
            alert("Invalid date");
            return;
        }
        try {
            const created = await createAlarm({ label, timeMs: tms });
            alarms.update((a) => [...a, created]);
            label = "";
            dtLocal = "";
        } catch (e) {
            console.error("create alarm", e);
            alert("Failed to create alarm");
        }
    }

    async function remove(id) {
        if (!confirm("Delete alarm?")) return;
        try {
            await deleteAlarm(id);
            alarms.update((a) => a.filter((x) => x.id !== id));
        } catch (e) {
            console.error("del alarm", e);
            alert("Failed to delete");
        }
    }

    async function toggle(a) {
        try {
            const newEnabled = !a.enabled;
            await updateAlarm(a.id, { enabled: newEnabled });
            alarms.update((list) =>
                list.map((x) =>
                    x.id === a.id ? { ...x, enabled: newEnabled } : x,
                ),
            );
        } catch (e) {
            console.error("toggle", e);
        }
    }

    function prettyTime(tms) {
        const d = new Date(tms);
        return d.toLocaleString();
    }
</script>

<div>
    <h3 style="margin-top:0; color:#666">Alarms</h3>

    <div class="form">
        <input type="text" placeholder="Label (optional)" bind:value={label} />
        <input type="datetime-local" bind:value={dtLocal} />
        <button on:click={addAlarm}>Add</button>
    </div>

    <div style="margin-top:1rem">
        {#if list.length === 0}
            <div class="meta">No alarms set.</div>
        {:else}
            {#each list as a}
                <div class="alarm">
                    <div>
                        <div>
                            <strong>{a.label || "Alarm"}</strong>
                            <span class="meta">— {prettyTime(a.timeMs)}</span>
                        </div>
                        <div class="meta">id: {a.id}</div>
                    </div>
                    <div class="actions">
                        <label
                            ><input
                                type="checkbox"
                                checked={a.enabled}
                                on:change={() => toggle(a)}
                            /> enabled</label
                        >
                        <button on:click={() => remove(a.id)}>Delete</button>
                    </div>
                </div>
            {/each}
        {/if}
    </div>
</div>

<style>
    .form {
        display: flex;
        gap: 0.5rem;
        align-items: center;
        flex-wrap: wrap;
    }
    input[type="text"] {
        flex: 1;
        padding: 0.4rem;
        border-radius: 6px;
        border: 1px solid #ddd;
    }
    input[type="datetime-local"] {
        padding: 0.35rem;
        border-radius: 6px;
        border: 1px solid #ddd;
    }
    .alarm {
        color: black;
        display: flex;
        justify-content: space-between;
        gap: 1rem;
        padding: 0.6rem 0.2rem;
        border-bottom: 1px dashed #eee;
        align-items: center;
    }
    .meta {
        color: #666;
        font-size: 0.9rem;
    }
    .actions button {
        margin-left: 0.4rem;
    }
</style>
