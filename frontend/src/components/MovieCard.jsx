import { useNavigate } from "react-router-dom";
import { motion } from "framer-motion";

// Deterministic gradient fallback when a movie has no poster, so the grid
// still looks intentional rather than broken.
const FALLBACKS = [
  "linear-gradient(135deg,#ff4d5e,#ff8a3d)",
  "linear-gradient(135deg,#6a5cff,#b14dff)",
  "linear-gradient(135deg,#1fb6ff,#00d4a7)",
  "linear-gradient(135deg,#ff6a88,#ff99ac)",
];

export default function MovieCard({ movie, index = 0 }) {
  const navigate = useNavigate();
  const fallback = FALLBACKS[movie.id % FALLBACKS.length];

  return (
    <motion.article
      className="movie-card"
      onClick={() => navigate(`/movies/${movie.id}`)}
      initial={{ opacity: 0, y: 24 }}
      animate={{ opacity: 1, y: 0 }}
      transition={{ duration: 0.4, delay: Math.min(index * 0.05, 0.4) }}
      whileHover={{ y: -6 }}
    >
      <div className="poster" style={{ background: fallback }}>
        {movie.poster_url ? (
          <img src={movie.poster_url} alt={movie.title} loading="lazy"
            onError={(e) => (e.currentTarget.style.display = "none")} />
        ) : (
          <span className="poster-letter">{movie.title?.[0]}</span>
        )}
        <div className="poster-glow" />
        <span className="duration-chip">{movie.duration}m</span>
      </div>
      <div className="movie-meta">
        <h3>{movie.title}</h3>
        <div className="genres">
          {(movie.genres || []).slice(0, 2).map((g) => (
            <span key={g.id} className="chip chip-accent">{g.name}</span>
          ))}
        </div>
      </div>
    </motion.article>
  );
}
