import { useEffect, useMemo, useState } from "react";
import { useParams, useNavigate, Link } from "react-router-dom";
import { motion } from "framer-motion";
import client, { errMessage } from "../api/client";
import "./Movies.css";

const fmtTime = (iso) =>
  new Date(iso).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" });
const fmtDay = (iso) =>
  new Date(iso).toLocaleDateString([], { weekday: "short", month: "short", day: "numeric" });

export default function MovieDetail() {
  const { id } = useParams();
  const navigate = useNavigate();
  const [movie, setMovie] = useState(null);
  const [showtimes, setShowtimes] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    let alive = true;
    (async () => {
      try {
        const [m, s] = await Promise.all([
          client.get(`/movies/${id}`),
          client.get("/showtimes"),
        ]);
        if (!alive) return;
        setMovie(m.data.movie || m.data);
        const all = Array.isArray(s.data) ? s.data : s.data.showtimes || [];
        setShowtimes(all.filter((st) => String(st.movie_id) === String(id)));
      } catch (err) {
        if (alive) setError(errMessage(err));
      } finally {
        if (alive) setLoading(false);
      }
    })();
    return () => { alive = false; };
  }, [id]);

  // Group showtimes by theater for a cleaner layout.
  const grouped = useMemo(() => {
    const map = new Map();
    for (const st of showtimes) {
      const key = st.theater?.id || "other";
      if (!map.has(key)) map.set(key, { theater: st.theater, slots: [] });
      map.get(key).slots.push(st);
    }
    return [...map.values()];
  }, [showtimes]);

  if (loading) return <div className="page container"><div className="spinner" /></div>;
  if (error) return <div className="page container"><div className="empty">⚠️ {error}</div></div>;
  if (!movie) return null;

  return (
    <motion.main className="page container"
      initial={{ opacity: 0, y: 12 }} animate={{ opacity: 1, y: 0 }} exit={{ opacity: 0 }}>
      <Link to="/" className="back-link">← Back to movies</Link>

      <div className="detail-top">
        <motion.div className="detail-poster"
          initial={{ opacity: 0, scale: 0.96 }} animate={{ opacity: 1, scale: 1 }} transition={{ duration: 0.5 }}
          style={{ background: "linear-gradient(135deg,#ff4d5e,#ff8a3d)" }}>
          {movie.poster_url
            ? <img src={movie.poster_url} alt={movie.title} onError={(e) => (e.currentTarget.style.display = "none")} />
            : <span className="poster-letter">{movie.title?.[0]}</span>}
        </motion.div>

        <div className="detail-info">
          <h1>{movie.title}</h1>
          <div className="meta-row">
            <span className="chip">⏱ {movie.duration} min</span>
            {(movie.genres || []).map((g) => <span key={g.id} className="chip chip-accent">{g.name}</span>)}
          </div>
          <p className="desc">{movie.description || "No description available."}</p>
        </div>
      </div>

      <section className="showtimes">
        <h2>Showtimes</h2>
        {grouped.length === 0 && <div className="empty">No showtimes scheduled yet. Check back soon.</div>}
        <div className="showtime-groups">
          {grouped.map(({ theater, slots }, gi) => (
            <motion.div key={gi} className="card showtime-group"
              initial={{ opacity: 0, y: 16 }} animate={{ opacity: 1, y: 0 }} transition={{ delay: gi * 0.08 }}>
              <div className="theater-name">{theater?.name || "Theater"}</div>
              <div className="theater-addr">{theater?.address || ""}</div>
              <div className="slot-row">
                {slots.sort((a, b) => new Date(a.start_time) - new Date(b.start_time)).map((st) => (
                  <button key={st.id} className="slot" onClick={() => navigate(`/book/${st.id}`)}>
                    <span>{fmtTime(st.start_time)}</span>
                    <span className="price">{fmtDay(st.start_time)} · ₹{st.price}</span>
                  </button>
                ))}
              </div>
            </motion.div>
          ))}
        </div>
      </section>
    </motion.main>
  );
}
