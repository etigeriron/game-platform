import type { AuthProvider } from "react-admin";
import type { ApiResponse, LoginResponse } from "../types";

const API_URL = import.meta.env.VITE_API_URL || "http://localhost:51311";

const authProvider: AuthProvider = {
  login: async ({ username, password }) => {
    const response = await fetch(`${API_URL}/v1/admin/auth/login`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ email: username, password }),
    });

    if (!response.ok) {
      const error = await response.json();
      throw new Error(error?.error?.message || "로그인 실패");
    }

    const result: ApiResponse<LoginResponse> = await response.json();
    const { token, admin } = result.data;

    localStorage.setItem("token", token.access_token);
    localStorage.setItem("refresh_token", token.refresh_token);
    localStorage.setItem("admin", JSON.stringify(admin));
  },

  logout: () => {
    localStorage.removeItem("token");
    localStorage.removeItem("refresh_token");
    localStorage.removeItem("admin");
    return Promise.resolve();
  },

  checkAuth: () => {
    return localStorage.getItem("token") ? Promise.resolve() : Promise.reject();
  },

  checkError: (error) => {
    const status = error.status;
    if (status === 401 || status === 403) {
      localStorage.removeItem("token");
      localStorage.removeItem("refresh_token");
      localStorage.removeItem("admin");
      return Promise.reject();
    }
    return Promise.resolve();
  },

  getIdentity: () => {
    const adminStr = localStorage.getItem("admin");
    if (!adminStr) return Promise.reject();

    const admin = JSON.parse(adminStr);
    return Promise.resolve({
      id: admin.id,
      fullName: admin.name,
      avatar: undefined,
    });
  },

  getPermissions: () => {
    const adminStr = localStorage.getItem("admin");
    if (!adminStr) return Promise.resolve(undefined);

    const admin = JSON.parse(adminStr);
    return Promise.resolve(admin.role);
  },
};

export default authProvider;
