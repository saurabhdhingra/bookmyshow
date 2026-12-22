import { useState } from "react";
import { Link, useNavigate, useLocation } from "react-router-dom";
import { motion } from "framer-motion";
import { useAuth } from "../context/AuthContext";
import { errMessage } from "../api/client";
import "./Auth.css";

export default function Login() {
  const { login } = useAuth();
  const navigate = useNavigate();
  const location = useLocation();
  const [form, setForm] = useState({ email: "", password: "" });
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  const from = location.state?.from?.pathname || "/";

  const submit = async (e) => {
    e.preventDefault();
    setError("");
    setLoading(true);
    try {
      await login(form.email, form.password);
      navigate(from, { replace: true });
    } catch (err) {
      setError(errMessage(err));
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="auth">
      <aside className="auth-aside">
        <div className="orb" style={{ width: 260, height: 260, background: "#ff4d5e", top: "30%", left: "10%" }} />
        <Link to="/login" className="brand">
          <span className="brand-dot" /> book<span className="brand-accent">my</span>show
        </Link>
        <div className="auth-hero">
          <motion.h1 initial={{ opacity: 0, y: 20 }} animate={{ opacity: 1, y: 0 }} transition={{ duration: 0.6 }}>
            Your seat to<br />every story.
          </motion.h1>
          <motion.p initial={{ opacity: 0 }} animate={{ opacity: 1 }} transition={{ delay: 0.2, duration: 0.6 }}>
            Browse what's showing, pick the perfect seat, and book in seconds — a clean,
            modern reservation experience.
          </motion.p>
        </div>
        <div className="auth-marquee">
          {["Now Showing", "Instant booking", "Pick your seat", "No fuss"].map((t) => (
            <span key={t} className="chip">{t}</span>
          ))}
        </div>
      </aside>

      <div className="auth-form-wrap">
        <motion.form
          className="auth-form"
          onSubmit={submit}
          initial={{ opacity: 0, y: 24 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.5 }}
        >
          <h2>Welcome back</h2>
          <p className="sub">Sign in to continue to your bookings.</p>

          {error && <div className="auth-err">{error}</div>}

          <div className="field">
            <label htmlFor="email">Email</label>
            <input id="email" className="input" type="email" required placeholder="you@example.com"
              value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} />
          </div>
          <div className="field">
            <label htmlFor="password">Password</label>
            <input id="password" className="input" type="password" required placeholder="••••••••"
              value={form.password} onChange={(e) => setForm({ ...form, password: e.target.value })} />
          </div>

          <button className="btn btn-primary" disabled={loading}>
            {loading ? "Signing in…" : "Sign in"}
          </button>

          <p className="auth-switch">
            New here? <Link to="/register">Create an account</Link>
          </p>

          <div className="auth-hint">
            Demo admin — <code>admin@example.com</code> / <code>admin123</code>
          </div>
        </motion.form>
      </div>
    </div>
  );
}
