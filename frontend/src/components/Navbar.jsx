import { Link, NavLink, useNavigate } from "react-router-dom";
import { motion } from "framer-motion";
import { useAuth } from "../context/AuthContext";
import "./Navbar.css";

export default function Navbar() {
  const { user, isAuthed, logout } = useAuth();
  const navigate = useNavigate();

  const handleLogout = () => {
    logout();
    navigate("/login");
  };

  return (
    <motion.header
      className="nav"
      initial={{ y: -64, opacity: 0 }}
      animate={{ y: 0, opacity: 1 }}
      transition={{ duration: 0.5, ease: [0.22, 1, 0.36, 1] }}
    >
      <div className="container nav-inner">
        <Link to="/" className="brand">
          <span className="brand-dot" />
          book<span className="brand-accent">my</span>show
        </Link>

        {isAuthed && (
          <nav className="nav-links">
            <NavLink to="/" end className={({ isActive }) => (isActive ? "active" : "")}>
              Movies
            </NavLink>
            <NavLink to="/bookings" className={({ isActive }) => (isActive ? "active" : "")}>
              My Bookings
            </NavLink>
            <div className="nav-user">
              <div className="avatar" title={user?.email}>
                {user?.name?.[0]?.toUpperCase() || "U"}
              </div>
              <button className="btn btn-ghost btn-sm" onClick={handleLogout}>
                Sign out
              </button>
            </div>
          </nav>
        )}
      </div>
    </motion.header>
  );
}
