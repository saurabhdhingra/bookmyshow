import { createContext, useContext, useState, useCallback, useMemo } from "react";
import client from "../api/client";

const AuthContext = createContext(null);

const readStoredUser = () => {
  try {
    return JSON.parse(localStorage.getItem("bms_user")) || null;
  } catch {
    return null;
  }
};

export function AuthProvider({ children }) {
  const [user, setUser] = useState(readStoredUser);

  const persist = useCallback((token, nextUser) => {
    localStorage.setItem("bms_token", token);
    localStorage.setItem("bms_user", JSON.stringify(nextUser));
    setUser(nextUser);
  }, []);

  const login = useCallback(
    async (email, password) => {
      const { data } = await client.post("/auth/login", { email, password });
      persist(data.token, data.user);
      return data.user;
    },
    [persist]
  );

  const register = useCallback(async (name, email, password) => {
    // Backend returns the created user but not a token, so we log in right after.
    await client.post("/auth/register", { name, email, password });
    const { data } = await client.post("/auth/login", { email, password });
    persist(data.token, data.user);
    return data.user;
  }, [persist]);

  const logout = useCallback(() => {
    localStorage.removeItem("bms_token");
    localStorage.removeItem("bms_user");
    setUser(null);
  }, []);

  const value = useMemo(
    () => ({ user, isAuthed: !!user, isAdmin: user?.role === "admin", login, register, logout }),
    [user, login, register, logout]
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export const useAuth = () => {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error("useAuth must be used within AuthProvider");
  return ctx;
};
