export const API_URL = import.meta.env.VITE_API_URL || "http://localhost:8080/api";

const TOKEN_KEY = "listavip_token";

export const getToken = () => sessionStorage.getItem(TOKEN_KEY);
export const setToken = (token) => sessionStorage.setItem(TOKEN_KEY, token);
export const clearToken = () => sessionStorage.removeItem(TOKEN_KEY);

export function logout() {
  clearToken();
  window.location.assign("/");
}

// fetch com Authorization; em 401 apaga o token e volta para "/"
export async function apiFetch(url, options = {}) {
  const headers = { ...(options.headers || {}) };
  const token = getToken();
  if (token) headers.Authorization = `Bearer ${token}`;

  const res = await fetch(url, { ...options, headers });
  if (res.status === 401) {
    logout();
    throw new Error("Sessão expirada. Faça login novamente.");
  }
  return res;
}
