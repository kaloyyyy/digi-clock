<script>
  import { onMount } from "svelte";
  export let label = "Alarm!";
  export let onClose = () => {};

  let audio;

  onMount(() => {
    audio = new Audio("/alarm.mp3");
    audio.loop = true;
    audio.play().catch(() => console.log("Audio autoplay blocked"));
  });

  function closePopup() {
    audio.pause();
    onClose();
  }
</script>

<div class="popup">
  <div class="content">
    <strong>⏰ {label}</strong>
    <button on:click={closePopup}>Dismiss</button>
  </div>
</div>

<style>
  .popup {
    position: fixed;
    bottom: 20px;
    right: 20px;
    background: #fffae6;
    border: 2px solid #ffb74d;
    border-radius: 8px;
    padding: 1rem 1.5rem;
    box-shadow: 0 4px 12px rgba(0,0,0,0.15);
    z-index: 9999;
    animation: slideIn 0.3s ease-out;
  }
  .content {
    display: flex;
    align-items: center;
    gap: 1rem;
  }
  button {
    background: #ff6f00;
    color: white;
    border: none;
    border-radius: 6px;
    padding: 0.3rem 0.7rem;
    cursor: pointer;
  }
  @keyframes slideIn {
    from { transform: translateX(200px); opacity: 0; }
    to { transform: translateX(0); opacity: 1; }
  }
</style>
