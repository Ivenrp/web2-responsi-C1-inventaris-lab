// Navbar sederhana yang dipakai berulang di semua halaman setelah login.
function renderNavbar(active) {
  const user = getUser();
  const el = document.getElementById("navbar");
  if (!el) return;

  const links = [
    { href: "dashboard.html", label: "Barang", key: "barang" },
    { href: "kategori.html", label: "Kategori", key: "kategori" },
    { href: "peminjaman.html", label: "Peminjaman", key: "peminjaman" },
  ];

  el.innerHTML = `
    <div class="brand">Inventaris Lab</div>
    <nav>
      ${links
        .map(
          (l) =>
            `<a href="${l.href}" class="${l.key === active ? "active" : ""}">${l.label}</a>`
        )
        .join("")}
      <a href="#" id="logoutLink">Logout (${user ? escapeHtml(user.nama) : ""})</a>
    </nav>
  `;

  document.getElementById("logoutLink").addEventListener("click", async (e) => {
    e.preventDefault();
    await api.logout();
    clearToken();
    window.location.href = "login.html";
  });
}
