import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { motion, AnimatePresence } from "framer-motion";
import client, { errMessage } from "../api/client";
import { useToast } from "../context/ToastContext";
import "./Movies.css";

const fmt = (iso) =>
  iso ? new Date(iso).toLocaleString([], { weekday: "short", month: "short", day: "numeric", hour: "2-digit", minute: "2-digit" }) : "";

export default function MyBookings() {
  const { show } = useToast();
  const [bookings, setBookings] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [cancelling, setCancelling] = useState(null);

  const load = async () => {
    try {
      const { data } = await client.get("/reservations");
      setBookings(Array.isArray(data) ? data : data.reservations || []);
    } catch (err) {
      setError(errMessage(err));
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { load(); }, []);

  const cancel = async (id) => {
    setCancelling(id);
    try {
      await client.put(`/reservations/${id}/cancel`);
      show("Booking cancelled", "ok");
      setBookings((prev) => prev.map((b) => (b.id === id ? { ...b, status: "cancelled" } : b)));
    } catch (err) {
      show(errMessage(err), "err");
    } finally {
      setCancelling(null);
    }
  };

  const seatsOf = (b) =>
    (b.reserved_seats || []).map((s) => `${s.row}${s.number}`).join(", ") || "—";

  return (
    <motion.main className="page container"
      initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }}>
      <h1 style={{ marginBottom: 6 }}>My bookings</h1>
      <p className="muted" style={{ marginBottom: 32 }}>Your reserved shows, all in one place.</p>

      {loading && <div className="spinner" />}
      {error && !loading && <div className="empty">⚠️ {error}</div>}

      {!loading && !error && bookings.length === 0 && (
        <div className="empty">
          You haven't booked anything yet. <Link to="/" style={{ color: "var(--accent)" }}>Browse movies →</Link>
        </div>
      )}

      <div className="booking-list">
        <AnimatePresence>
          {bookings.map((b, i) => {
            const movie = b.showtime?.movie;
            return (
              <motion.div key={b.id} className="card booking-row" layout
                initial={{ opacity: 0, y: 16 }} animate={{ opacity: 1, y: 0 }}
                exit={{ opacity: 0 }} transition={{ delay: i * 0.05 }}>
                <div className="b-poster" style={{ background: "linear-gradient(135deg,#ff4d5e,#ff8a3d)" }}>
                  {movie?.poster_url
                    ? <img src={movie.poster_url} alt="" onError={(e) => (e.currentTarget.style.display = "none")} />
                    : (movie?.title?.[0] || "🎬")}
                </div>
                <div className="b-main">
                  <h3>{movie?.title || "Movie"}</h3>
                  <div className="b-sub">
                    {b.showtime?.theater?.name ? `${b.showtime.theater.name} · ` : ""}
                    {fmt(b.showtime?.start_time)}
                  </div>
                  <div className="b-sub" style={{ marginTop: 4 }}>
                    Seats <strong style={{ color: "var(--text)" }}>{seatsOf(b)}</strong> · ₹{b.total_price}
                  </div>
                </div>
                <div style={{ display: "flex", flexDirection: "column", alignItems: "flex-end", gap: 12 }}>
                  <span className={`status-badge status-${b.status}`}>{b.status}</span>
                  {b.status === "confirmed" && (
                    <button className="btn btn-ghost btn-sm" disabled={cancelling === b.id} onClick={() => cancel(b.id)}>
                      {cancelling === b.id ? "Cancelling…" : "Cancel"}
                    </button>
                  )}
                </div>
              </motion.div>
            );
          })}
        </AnimatePresence>
      </div>
    </motion.main>
  );
}
