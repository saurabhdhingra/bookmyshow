import axios from "axios";

// Base URL comes from Vite env so the same build works in Docker (nginx proxy)
// and in local dev. Falls back to the Go backend's default dev port.
const baseURL = import.meta.env.VITE_API_URL || "http://localhost:8080/api";

const client = axios.create({ baseURL });

// Attach the JWT (if present) to every request.
client.interceptors.request.use((config) => {
  const token = localStorage.getItem("bms_token");
  if (token) config.headers.Authorization = `Bearer ${token}`;
  return config;
});

// On a 401 the token is stale/invalid — clear it and bounce to login.
client.interceptors.response.use(
  (res) => res,
  (err) => {
    if (err.response?.status === 401 && !err.config.url.includes("/auth/")) {
      localStorage.removeItem("bms_token");
      localStorage.removeItem("bms_user");
      if (window.location.pathname !== "/login") window.location.href = "/login";
    }
    return Promise.reject(err);
  }
);

// Normalises axios errors into a readable message for the UI.
export const errMessage = (err) =>
  err?.response?.data?.error || err?.message || "Something went wrong";

export default client;
