# 🕒 Digi-Clock

A **digital clock web app** with support for **alarms** and a **stopwatch**, built using:

- **Frontend**: [Svelte](https://svelte.dev)  
- **Backend**: [Go](https://go.dev)  
- **Data storage**: [Redis](https://redis.io)  

The app supports real-time updates via **WebSockets** and system/browser notifications for alarms.

---

## 🚀 Features
- Digital clock with live updates  
- Create, update, delete alarms  
- Browser notifications + popup alerts for alarms  
- Stopwatch with start/stop/reset controls  
- Persistent storage using Redis  
- Real-time communication over WebSockets  

---

## ⚙️ Getting Started

### 1. Clone the repo
```bash
git clone git@github.com:kaloyyyy/digi-clock.git
cd digi-clock
````

### 2. Run Redis

Make sure Redis is installed and running:

```bash
redis-server
```

### 3. Run the Go backend

```bash
cd server
go run main.go
```

The backend runs on:
👉 `http://localhost:8080`

### 4. Run the Svelte frontend

In another terminal:

```bash
cd frontend
npm install
npm run dev
```

The frontend runs on:
👉 `http://localhost:5173`

---

## 🖼️ Screenshots

*(Add screenshots of the clock, alarms, and stopwatch here later!)*

---

## 📦 Tech Stack

* **Svelte** — frontend UI
* **Go** — backend REST + WebSockets
* **Redis** — data persistence

---


