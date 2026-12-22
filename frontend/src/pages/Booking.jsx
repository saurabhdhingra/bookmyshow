import { useEffect, useMemo, useState } from "react";
import { useParams, useNavigate, Link } from "react-router-dom";
import { motion } from "framer-motion";
import client, { errMessage } from "../api/client";
import { useToast } from "../context/ToastContext";
import "./Movies.css";

export default function Booking() {
  const { showtimeId } = useParams();
  const navigate = useNavigate();
  const { show } = useToast();

  const [showtime, setShowtime] = useState(null);
  const [seats, setSeats] = useState([]);
  const [selected, setSelected] = useState([]); // seat IDs
  const [loading, setLoading] = useState(true);
  const [booking, setBooking] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    let alive = true;
    (async () => {
      try {
        const [st, se] = await Promise.all([
          client.get(`/showtimes/${showtimeId}`),
          client.get(`/showtimes/${showtimeId}/seats`),
        ]);
        if (!alive) return;
        setShowtime(st.data.showtime || st.data);
        setSeats(Array.isArray(se.data) ? se.data : se.data.seats || []);
      } catch (err) {
        if (alive) setError(errMessage(err));
      } finally {
        if (alive) setLoading(false);
      }
    })();
    return () => { alive = false; };
  }, [showtimeId]);

  // Build a row -> seats[] map, rows sorted, seats sorted by number.
  const rows = useMemo(() => {
    const map = new Map();
    for (const s of seats) {
      if (!map.has(s.row)) map.set(s.row, []);
      map.get(s.row).push(s);
    }
    return [...map.entries()]
      .sort(([a], [b]) => a.localeCompare(b))
      .map(([row, list]) => [row, list.sort((x, y) => x.number - y.number)]);
  }, [seats]);

  const price = showtime?.price || 0;
  const total = selected.length * price;

  const toggle = (seat) => {
    if (seat.status === "reserved") return;
    setSelected((prev) =>
      prev.includes(seat.id) ? prev.filter((id) => id !== seat.id) : [...prev, seat.id]
    );
  };

  const confirm = async () => {
    if (selected.length === 0) return;
    setBooking(true);
    try {
      await client.post("/reservations", { showtime_id: Number(showtimeId), seat_ids: selected });
      show(`Booked ${selected.length} seat${selected.length > 1 ? "s" : ""}! 🎉`, "ok");
      navigate("/bookings");
    } catch (err) {
      show(errMessage(err), "err");
      setBooking(false);
    }
  };

  const seatLabel = (s) => `${s.row}${s.number}`;
  const selectedLabels = seats.filter((s) => selected.includes(s.id)).map(seatLabel);

  if (loading) return <div className="page container"><div className="spinner" /></div>;
  if (error) return <div className="page container"><div className="empty">⚠️ {error}</div></div>;

  return (
    <motion.main className="page container"
      initial={{ opacity: 0, y: 12 }} animate={{ opacity: 1, y: 0 }} exit={{ opacity: 0 }}>
      <Link to={showtime?.movie_id ? `/movies/${showtime.movie_id}` : "/"} className="back-link">
        ← Back
      </Link>
      <h1 style={{ marginBottom: 6 }}>{showtime?.movie?.title || "Select your seats"}</h1>
      <p className="muted" style={{ marginBottom: 32 }}>
        {showtime?.theater?.name ? `${showtime.theater.name} · ` : ""}
        {showtime?.screen?.name || ""}
      </p>

      <div className="booking-layout">
        <div className="card" style={{ padding: "32px 24px" }}>
          <div className="screen-curve"><span className="screen-label">Screen</span></div>

          {rows.length === 0 && <div className="empty">No seats configured for this screen.</div>}

          <div className="seat-rows">
            {rows.map(([row, list]) => (
              <div className="seat-row" key={row}>
                <span className="row-label">{row}</span>
                {list.map((seat) => {
                  const isSel = selected.includes(seat.id);
                  const cls = `seat ${isSel ? "selected" : ""} ${seat.status === "reserved" ? "reserved" : ""}`;
                  return (
                    <button key={seat.id} className={cls} disabled={seat.status === "reserved"}
                      onClick={() => toggle(seat)} title={seatLabel(seat)}>
                      {seat.number}
                    </button>
                  );
                })}
              </div>
            ))}
          </div>

          <div className="legend">
            <span><i className="dot" style={{ background: "var(--surface-strong)", border: "1px solid var(--border-strong)" }} /> Available</span>
            <span><i className="dot" style={{ background: "var(--accent-grad)" }} /> Selected</span>
            <span><i className="dot" style={{ background: "#26262e" }} /> Reserved</span>
          </div>
        </div>

        <motion.aside className="card summary" layout>
          <h3>Booking summary</h3>
          <div className="line"><span>Price / seat</span><strong>₹{price}</strong></div>
          <div className="line"><span>Seats</span><strong>{selected.length}</strong></div>
          <div className="selected-seats">
            {selectedLabels.map((l) => <span key={l} className="chip chip-accent">{l}</span>)}
          </div>
          <div className="divider" />
          <div className="line total"><span>Total</span><span>₹{total}</span></div>
          <button className="btn btn-primary" disabled={selected.length === 0 || booking} onClick={confirm}>
            {booking ? "Booking…" : selected.length ? `Confirm ${selected.length} seat${selected.length > 1 ? "s" : ""}` : "Select a seat"}
          </button>
        </motion.aside>
      </div>
    </motion.main>
  );
}
