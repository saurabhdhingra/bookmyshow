import { useEffect, useMemo, useState } from "react";
import { motion } from "framer-motion";
import client, { errMessage } from "../api/client";
import { useAuth } from "../context/AuthContext";
import MovieCard from "../components/MovieCard";
import "./Movies.css";

export default function Movies() {
  const { user } = useAuth();
  const [movies, setMovies] = useState([]);
  const [genres, setGenres] = useState([]);
  const [activeGenre, setActiveGenre] = useState(null);
  const [query, setQuery] = useState("");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    let alive = true;
    (async () => {
      try {
        const [m, g] = await Promise.all([client.get("/movies"), client.get("/genres")]);
        if (!alive) return;
        setMovies(Array.isArray(m.data) ? m.data : m.data.movies || []);
        setGenres(Array.isArray(g.data) ? g.data : g.data.genres || []);
      } catch (err) {
        if (alive) setError(errMessage(err));
      } finally {
        if (alive) setLoading(false);
      }
    })();
    return () => { alive = false; };
  }, []);

  const visible = useMemo(() => {
    return movies.filter((m) => {
      const matchesGenre = !activeGenre || (m.genres || []).some((g) => g.id === activeGenre);
      const matchesQuery = !query || m.title.toLowerCase().includes(query.toLowerCase());
      return matchesGenre && matchesQuery;
    });
  }, [movies, activeGenre, query]);

  return (
    <motion.main
      className="page container"
      initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }}
    >
      <section className="hero">
        <div>
          <p className="eyebrow">Hi {user?.name?.split(" ")[0] || "there"} 👋</p>
          <h1>What are you watching tonight?</h1>
          <p className="muted hero-sub">Browse now-showing films and grab your seats in seconds.</p>
        </div>
        <div className="search">
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
            <circle cx="11" cy="11" r="7" /><path d="m21 21-4.3-4.3" />
          </svg>
          <input placeholder="Search movies…" value={query} onChange={(e) => setQuery(e.target.value)} />
        </div>
      </section>

      {genres.length > 0 && (
        <div className="genre-bar">
          <button className={`genre-pill ${!activeGenre ? "on" : ""}`} onClick={() => setActiveGenre(null)}>
            All
          </button>
          {genres.map((g) => (
            <button key={g.id} className={`genre-pill ${activeGenre === g.id ? "on" : ""}`}
              onClick={() => setActiveGenre(g.id)}>
              {g.name}
            </button>
          ))}
        </div>
      )}

      {loading && <div className="spinner" />}
      {error && !loading && <div className="empty">⚠️ {error}</div>}

      {!loading && !error && visible.length === 0 && (
        <div className="empty">No movies match your search yet.</div>
      )}

      <div className="movie-grid">
        {visible.map((m, i) => <MovieCard key={m.id} movie={m} index={i} />)}
      </div>
    </motion.main>
  );
}
