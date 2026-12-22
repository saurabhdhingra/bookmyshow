import { Routes, Route, Navigate, useLocation } from "react-router-dom";
import { AnimatePresence } from "framer-motion";
import Navbar from "./components/Navbar";
import ProtectedRoute from "./components/ProtectedRoute";
import Login from "./pages/Login";
import Register from "./pages/Register";
import Movies from "./pages/Movies";
import MovieDetail from "./pages/MovieDetail";
import Booking from "./pages/Booking";
import MyBookings from "./pages/MyBookings";

export default function App() {
  const location = useLocation();
  const bare = ["/login", "/register"].includes(location.pathname);

  return (
    <>
      {!bare && <Navbar />}
      <AnimatePresence mode="wait">
        <Routes location={location} key={location.pathname}>
          <Route path="/login" element={<Login />} />
          <Route path="/register" element={<Register />} />
          <Route path="/" element={<ProtectedRoute><Movies /></ProtectedRoute>} />
          <Route path="/movies/:id" element={<ProtectedRoute><MovieDetail /></ProtectedRoute>} />
          <Route path="/book/:showtimeId" element={<ProtectedRoute><Booking /></ProtectedRoute>} />
          <Route path="/bookings" element={<ProtectedRoute><MyBookings /></ProtectedRoute>} />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </AnimatePresence>
    </>
  );
}
