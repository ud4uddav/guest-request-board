import { useEffect, useState } from "react";

const API = "http://localhost:8080";
const CATEGORIES = ["all", "housekeeping", "maintenance", "front desk", "other"];

export default function App() {
  const [requests, setRequests] = useState([]);
  const [room, setRoom] = useState("");
  const [message, setMessage] = useState("");
  const [filter, setFilter] = useState("all");
  const [error, setError] = useState("");

  async function load() {
    const res = await fetch(`${API}/requests`);
    setRequests(await res.json());
  }

  useEffect(() => {
    load();
  }, []);

  async function submit(e) {
    e.preventDefault();
    setError("");
    const res = await fetch(`${API}/requests`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ room, message }),
    });
    if (!res.ok) {
      setError(await res.text());
      return;
    }
    setRoom("");
    setMessage("");
    load();
  }

  async function markDone(id) {
    await fetch(`${API}/requests/${id}/done`, { method: "PATCH" });
    load();
  }

  const visible = requests.filter(
    (r) => filter === "all" || r.category === filter
  );

  return (
    <div style={{ maxWidth: 600, margin: "2rem auto", fontFamily: "sans-serif" }}>
      <h1>Guest Request Board</h1>

      <form onSubmit={submit} style={{ display: "flex", gap: 8, marginBottom: 16 }}>
        <input
          placeholder="Room"
          value={room}
          onChange={(e) => setRoom(e.target.value)}
          style={{ width: 70 }}
        />
        <input
          placeholder="What does the guest need?"
          value={message}
          onChange={(e) => setMessage(e.target.value)}
          style={{ flex: 1 }}
        />
        <button type="submit">Add</button>
      </form>
      {error && <p style={{ color: "crimson" }}>{error}</p>}

      <div style={{ marginBottom: 16 }}>
        {CATEGORIES.map((c) => (
          <button
            key={c}
            onClick={() => setFilter(c)}
            style={{ marginRight: 6, fontWeight: filter === c ? "bold" : "normal" }}
          >
            {c}
          </button>
        ))}
      </div>

      {visible.length === 0 && <p>No requests.</p>}
      {visible.map((r) => (
        <div
          key={r.id}
          style={{
            display: "flex",
            justifyContent: "space-between",
            alignItems: "center",
            padding: "8px 0",
            borderBottom: "1px solid #ddd",
            opacity: r.done ? 0.5 : 1,
          }}
        >
          <span>
            <strong>Room {r.room}</strong> [{r.category}] {r.message}
          </span>
          {!r.done && <button onClick={() => markDone(r.id)}>Done</button>}
        </div>
      ))}
    </div>
  );
}