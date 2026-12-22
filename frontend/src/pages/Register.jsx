import { useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { motion } from "framer-motion";
import { useAuth } from "../context/AuthContext";
import { errMessage } from "../api/client";
import "./Auth.css";

export default function Register() {
  const { register } = useAuth();
  const navigate = useNavigate();
  const [form, setForm] = useState({ name: "", email: "", password: "" });
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  const submit = async (e) => {
    e.preventDefault();
    setError("");
    setLoading(true);
    try {
      await register(form.name, form.email, form.password);
      navigate("/", { replace: true });
    } catch (err) {
      setError(errMessage(err));
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="auth">
      <aside className="auth-aside">
        <div className="orb" style={{ width: 240, height: 240, background: "#ff8a3d", top: "45%", left: "20%" }} />
        <Link to="/login" className="brand">
          <span className="brand-dot" /> book<span className="brand-accent">my</span>show
        </Link>
        <div className="auth-hero">
          <motion.h1 initial={{ opacity: 0, y: 20 }} animate={{ opacity: 1, y: 0 }} transition={{ duration: 0.6 }}>
            Lights, camera,<br />book.
          </motion.h1>
          <motion.p initial={{ opacity: 0 }} animate={{ opacity: 1 }} transition={{ delay: 0.2, duration: 0.6 }}>
            Create your account and start reserving seats for the latest releases in seconds.
          </motion.p>
        </div>
        <div className="auth-marquee">
          {["Free to join", "Real-time seats", "Manage bookings"].map((t) => (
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
          <h2>Create account</h2>
          <p className="sub">Join and book your first show.</p>

          {error && <div className="auth-err">{error}</div>}

          <div className="field">
            <label htmlFor="name">Full name</label>
            <input id="name" className="input" required minLength={3} placeholder="Jane Doe"
              value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} />
          </div>
          <div className="field">
            <label htmlFor="email">Email</label>
            <input id="email" className="input" type="email" required placeholder="you@example.com"
              value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} />
          </div>
          <div className="field">
            <label htmlFor="password">Password</label>
            <input id="password" className="input" type="password" required minLength={6} placeholder="At least 6 characters"
              value={form.password} onChange={(e) => setForm({ ...form, password: e.target.value })} />
          </div>

          <button className="btn btn-primary" disabled={loading}>
            {loading ? "Creating…" : "Create account"}
          </button>

          <p className="auth-switch">
            Already have an account? <Link to="/login">Sign in</Link>
          </p>
        </motion.form>
      </div>
    </div>
  );
}
