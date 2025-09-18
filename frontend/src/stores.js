// src/stores.js
import { writable } from "svelte/store";

export const now = writable(new Date().toISOString()); // RFC3339 string from backend
export const alarms = writable([]); // list of alarm objects
export const stopwatch = writable({
  running: false,
  startMs: 0,
  elapsedMs: 0
});
