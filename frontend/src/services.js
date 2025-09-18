// src/services.js
export async function getAlarms() {
  const res = await fetch("/api/alarms");
  console.log("getAlarms", res);
  if (!res.ok) throw new Error("Failed to load alarms");
  return res.json();
}

export async function createAlarm({ label, timeMs }) {
  const res = await fetch("/api/alarms", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ label, timeMs })
  });
  if (!res.ok) throw new Error("Failed to create alarm");
  return res.json();
}

export async function deleteAlarm(id) {
  const res = await fetch(`/api/alarm/${id}`, { method: "DELETE" });
  if (!res.ok && res.status !== 204) throw new Error("Failed to delete alarm");
}

export async function updateAlarm(id, patch) {
  const res = await fetch(`/api/alarm/${id}`, {
    method: "PATCH",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(patch)
  });
  if (!res.ok && res.status !== 204) throw new Error("Failed to update alarm");
}

// stopwatch
export async function getStopwatch() {
  const res = await fetch("/api/stopwatch");
  if (!res.ok) throw new Error("Failed to get stopwatch");
  return res.json();
} 

export async function controlStopwatch(op) {
  const res = await fetch("/api/stopwatch", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ op })
  });
  if (!res.ok) throw new Error("Stopwatch op failed");
  return res.json();
}
