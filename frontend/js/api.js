// Helper kecil untuk semua pemanggilan API.
// Semua fungsi mengembalikan Promise yang resolve ke body JSON respons,
// dan otomatis redirect ke login.html kalau dapat 401.

function getToken() {
  return localStorage.getItem("token");
}

function setToken(token) {
  localStorage.setItem("token", token);
}

function clearToken() {
  localStorage.removeItem("token");
  localStorage.removeItem("user");
}

function getUser() {
  const raw = localStorage.getItem("user");
  try {
    return raw ? JSON.parse(raw) : null;
  } catch {
    return null;
  }
}

function setUser(user) {
  localStorage.setItem("user", JSON.stringify(user));
}

async function apiRequest(path, options = {}) {
  const headers = {
    "Content-Type": "application/json",
    ...(options.headers || {}),
  };

  const token = getToken();
  if (token) {
    headers["Authorization"] = `Bearer ${token}`;
  }

  let res;
  try {
    res = await fetch(`${API_BASE_URL}${path}`, { ...options, headers });
  } catch (err) {
    return { status: 0, ok: false, body: { message: "Tidak dapat terhubung ke server. Pastikan backend berjalan." } };
  }

  if (res.status === 401) {
    clearToken();
    // Sesuai ketentuan soal: respons 401 mengarahkan pengguna ke halaman login.
    if (!window.location.pathname.endsWith("login.html") && !window.location.pathname.endsWith("register.html")) {
      window.location.href = "login.html";
    }
  }

  const body = await res.json().catch(() => ({}));
  return { status: res.status, ok: res.ok, body };
}

const api = {
  register: (data) => apiRequest("/auth/register", { method: "POST", body: JSON.stringify(data) }),
  login: (data) => apiRequest("/auth/login", { method: "POST", body: JSON.stringify(data) }),
  profile: () => apiRequest("/auth/profile"),
  logout: () => apiRequest("/auth/logout", { method: "POST" }),

  getKategori: () => apiRequest("/kategori"),
  getKategoriByID: (id) => apiRequest(`/kategori/${id}`),
  createKategori: (data) => apiRequest("/kategori", { method: "POST", body: JSON.stringify(data) }),
  updateKategori: (id, data) => apiRequest(`/kategori/${id}`, { method: "PUT", body: JSON.stringify(data) }),
  deleteKategori: (id) => apiRequest(`/kategori/${id}`, { method: "DELETE" }),

  getBarang: (params = "") => apiRequest(`/barang${params}`),
  getBarangByID: (id) => apiRequest(`/barang/${id}`),
  createBarang: (data) => apiRequest("/barang", { method: "POST", body: JSON.stringify(data) }),
  updateBarang: (id, data) => apiRequest(`/barang/${id}`, { method: "PUT", body: JSON.stringify(data) }),
  deleteBarang: (id) => apiRequest(`/barang/${id}`, { method: "DELETE" }),

  getPeminjaman: (params = "") => apiRequest(`/peminjaman${params}`),
  getPeminjamanByID: (id) => apiRequest(`/peminjaman/${id}`),
  createPeminjaman: (data) => apiRequest("/peminjaman", { method: "POST", body: JSON.stringify(data) }),
  updateStatusPeminjaman: (id, status) =>
    apiRequest(`/peminjaman/${id}/status`, { method: "PUT", body: JSON.stringify({ status }) }),
  deletePeminjaman: (id) => apiRequest(`/peminjaman/${id}`, { method: "DELETE" }),
};

// Dipanggil di setiap halaman yang butuh login untuk memastikan ada token.
function requireAuth() {
  if (!getToken()) {
    window.location.href = "login.html";
  }
}

function requireAdmin() {
  const user = getUser();
  if (!user || user.role !== "admin") {
    alert("Halaman ini khusus admin");
    window.location.href = "dashboard.html";
  }
}

// Escape teks dari server sebelum dimasukkan ke innerHTML (cegah XSS).
function escapeHtml(v) {
  return String(v ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
}
