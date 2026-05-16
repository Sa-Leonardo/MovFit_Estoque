const api = {
  async request(path, options = {}) {
    const response = await fetch(path, {
      headers: { "Content-Type": "application/json", ...(options.headers || {}) },
      ...options,
    });

    const isJSON = response.headers.get("content-type")?.includes("application/json");
    const data = isJSON ? await response.json() : null;

    if (!response.ok) {
      throw new Error(data?.erro || "Nao foi possivel concluir a operacao.");
    }
    return data;
  },
  get(path) {
    return this.request(path);
  },
  post(path, body) {
    return this.request(path, { method: "POST", body: JSON.stringify(body) });
  },
  put(path, body) {
    return this.request(path, { method: "PUT", body: JSON.stringify(body) });
  },
  delete(path) {
    return this.request(path, { method: "DELETE" });
  },
};

function money(value) {
  return Number(value || 0).toLocaleString("pt-BR", { style: "currency", currency: "BRL" });
}

function dateTime(value) {
  if (!value) return "-";
  const normalized = value.includes("T") ? value : value.replace(" ", "T") + "Z";
  const date = new Date(normalized);
  if (Number.isNaN(date.getTime())) return value;
  return date.toLocaleString("pt-BR");
}

function escapeHTML(value) {
  return String(value ?? "").replace(/[&<>"']/g, char => ({
    "&": "&amp;",
    "<": "&lt;",
    ">": "&gt;",
    '"': "&quot;",
    "'": "&#039;",
  }[char]));
}

function toast(message, type = "success") {
  const container = document.querySelector("#toastContainer");
  if (!container) return alert(message);

  const id = `toast-${Date.now()}`;
  const bg = type === "danger" ? "text-bg-danger" : "text-bg-success";
  container.insertAdjacentHTML("beforeend", `
    <div id="${id}" class="toast align-items-center ${bg} border-0" role="alert" aria-live="assertive" aria-atomic="true">
      <div class="d-flex">
        <div class="toast-body">${escapeHTML(message)}</div>
        <button type="button" class="btn-close btn-close-white me-2 m-auto" data-bs-dismiss="toast" aria-label="Fechar"></button>
      </div>
    </div>
  `);
  const element = document.getElementById(id);
  const instance = bootstrap.Toast.getOrCreateInstance(element, { delay: 3200 });
  element.addEventListener("hidden.bs.toast", () => element.remove());
  instance.show();
}

function sidebar(active) {
  return `
    <aside class="sidebar">
      <div class="brand">
        <div class="brand-mark">AE</div>
        <div>
          <p class="brand-title">Academia Estoque</p>
          <span class="brand-subtitle">Controle local offline</span>
        </div>
      </div>
      <nav class="nav-menu">
        <a class="${active === "dashboard" ? "active" : ""}" href="/"><i class="bi bi-speedometer2"></i><span>Dashboard</span></a>
        <a class="${active === "produtos" ? "active" : ""}" href="/app/produtos"><i class="bi bi-box-seam"></i><span>Produtos</span></a>
        <a class="${active === "movimentacoes" ? "active" : ""}" href="/app/movimentacoes"><i class="bi bi-arrow-left-right"></i><span>Movimentacoes</span></a>
      </nav>
    </aside>
  `;
}

function baseLayout(active, title, subtitle, actions = "") {
  document.body.insertAdjacentHTML("afterbegin", `
    <div class="app-shell">
      ${sidebar(active)}
      <main class="main-content">
        <header class="topbar">
          <div>
            <h1 class="page-title">${escapeHTML(title)}</h1>
            <p class="page-subtitle">${escapeHTML(subtitle)}</p>
          </div>
          <div class="d-flex gap-2 flex-wrap">${actions}</div>
        </header>
        <div id="pageRoot"></div>
      </main>
    </div>
    <div id="toastContainer" class="toast-container position-fixed top-0 end-0 p-3"></div>
  `);
}

async function createBackup() {
  try {
    await api.post("/api/backup", {});
    toast("Backup criado em database/backups.");
  } catch (error) {
    toast(error.message, "danger");
  }
}
