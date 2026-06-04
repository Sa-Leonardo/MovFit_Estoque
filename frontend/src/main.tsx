import React, { useEffect, useState } from 'react';
import { createRoot } from 'react-dom/client';
import { BrowserRouter, NavLink, Route, Routes, useNavigate } from 'react-router-dom';
import {
  AlertTriangle, Archive, BarChart3, Boxes, ChevronsUpDown, Download,
  LayoutDashboard, Loader2, LogOut, PackagePlus, Plus, RefreshCcw, Save, Search,
  Settings as SettingsIcon, ShieldCheck, ShoppingCart, Trash2, Upload, X
} from 'lucide-react';
import './styles.css';
import { api } from './wails';

type Product = {
  id: number; name: string; category: string; barcode: string; cost_price: number;
  sale_price: number; quantity: number; min_stock: number; supplier: string;
  description: string; created_at: string; updated_at: string;
};
type Movement = {
  id: number; product_id: number; product_name: string; type: 'entrada' | 'saida';
  quantity: number; observation: string; responsible: string; unit_price: number; created_at: string;
};
type DashboardData = {
  total_products: number; low_stock_count: number; stock_value: number; monthly_entries: number; monthly_outputs: number;
  top_sellers: { product_name: string; quantity: number }[]; chart: { day: string; entries: number; outputs: number }[];
  low_stock: Product[];
};
type Settings = { id: number; gym_name: string; logo_path: string; theme: string; auto_backup: boolean; backup_folder: string; updated_at: string };

const emptyProduct: Product = {
  id: 0, name: '', category: '', barcode: '', cost_price: 0, sale_price: 0, quantity: 0,
  min_stock: 0, supplier: '', description: '', created_at: '', updated_at: ''
};

function money(value: number) {
  return new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'BRL' }).format(value || 0);
}

function formatMoneyInput(value: number) {
  return new Intl.NumberFormat('pt-BR', { minimumFractionDigits: 2, maximumFractionDigits: 2 }).format(value || 0);
}

function parseMoneyInput(value: string) {
  const normalized = value.replace(/[^\d,.-]/g, '').replace(/\./g, '').replace(',', '.');
  const parsed = Number(normalized);
  return Number.isFinite(parsed) ? Number(parsed.toFixed(2)) : 0;
}

function notifyDataChanged() {
  window.dispatchEvent(new Event('movfit:data-changed'));
}

function useToast() {
  const [toast, setToast] = useState('');
  const show = (message: string) => {
    setToast(message);
    window.setTimeout(() => setToast(''), 2800);
  };
  return { toast, show };
}

function App() {
  const [session, setSession] = useState(() => localStorage.getItem('movfit-session'));
  const toast = useToast();
  return (
    <BrowserRouter>
      {!session ? <Login onLogin={(token) => { localStorage.setItem('movfit-session', token); setSession(token); }} toast={toast.show} /> : (
        <Shell onLogout={() => { localStorage.removeItem('movfit-session'); setSession(null); }} toast={toast.show} />
      )}
      {toast.toast && <div className="toast">{toast.toast}</div>}
    </BrowserRouter>
  );
}

function Login({ onLogin, toast }: { onLogin: (token: string) => void; toast: (m: string) => void }) {
  const [username, setUsername] = useState('admin');
  const [password, setPassword] = useState('admin123');
  const [loading, setLoading] = useState(false);
  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setLoading(true);
    try {
      const res = await api.Login(username, password);
      onLogin(res.token);
    } catch (err: any) {
      toast(err.message || 'Falha no login');
    } finally {
      setLoading(false);
    }
  }
  return (
    <main className="login-screen">
      <section className="login-panel">
        <div className="brand-mark"><ShieldCheck size={30} /></div>
        <h1>MovFit Estoque</h1>
        <p>Controle local e seguro para produtos vendidos no balcão.</p>
        <form onSubmit={submit} className="stack">
          <label>Usuário<input value={username} onChange={(e) => setUsername(e.target.value)} autoFocus /></label>
          <label>Senha<input type="password" value={password} onChange={(e) => setPassword(e.target.value)} /></label>
          <button className="primary" disabled={loading}>{loading ? <Loader2 className="spin" /> : null} Entrar</button>
        </form>
      </section>
    </main>
  );
}

function Shell({ onLogout, toast }: { onLogout: () => void; toast: (m: string) => void }) {
  const nav = [
    ['/', LayoutDashboard, 'Dashboard'],
    ['/produtos', Boxes, 'Produtos'],
    ['/movimentacoes', PackagePlus, 'Movimentações'],
    ['/relatorios', BarChart3, 'Relatórios'],
    ['/configuracoes', SettingsIcon, 'Configurações'],
  ] as const;
  return (
    <div className="app-shell">
      <aside>
        <div className="side-brand"><div className="brand-mark small"><Archive size={20} /></div><span>MovFit</span></div>
        <nav>{nav.map(([to, Icon, label]) => <NavLink key={to} to={to}><Icon size={18} />{label}</NavLink>)}</nav>
        <button className="ghost logout" onClick={onLogout}><LogOut size={18} /> Sair</button>
      </aside>
      <main className="content">
        <Routes>
          <Route path="/" element={<Dashboard toast={toast} />} />
          <Route path="/produtos" element={<Products toast={toast} />} />
          <Route path="/movimentacoes" element={<Movements toast={toast} />} />
          <Route path="/relatorios" element={<Reports toast={toast} />} />
          <Route path="/configuracoes" element={<SettingsPage toast={toast} />} />
        </Routes>
      </main>
    </div>
  );
}

function Dashboard({ toast }: { toast: (m: string) => void }) {
  const navigate = useNavigate();
  const [data, setData] = useState<DashboardData | null>(null);
  useEffect(() => {
    let active = true;
    const load = () => api.GetDashboard().then((next) => {
      if (active) setData(next);
    }).catch((e) => toast(e.message));
    load();
    window.addEventListener('focus', load);
    window.addEventListener('movfit:data-changed', load);
    return () => {
      active = false;
      window.removeEventListener('focus', load);
      window.removeEventListener('movfit:data-changed', load);
    };
  }, [toast]);
  if (!data) return <Skeleton title="Dashboard" />;
  const chart = data.chart ?? [];
  const topSellers = data.top_sellers ?? [];
  const lowStock = data.low_stock ?? [];
  const entriesTrend = movementTrend(chart, 'entries');
  const outputsTrend = movementTrend(chart, 'outputs');
  return (
    <PageTitle title="Dashboard" subtitle="Visão geral das vendas e estoque da academia.">
      <div className="metrics">
        <Metric label="Valor em estoque" value={money(data.stock_value)} icon={<Boxes />} trend={`${data.total_products} produtos cadastrados`} />
        <Metric
          label="Estoque baixo"
          value={data.low_stock_count}
          icon={<AlertTriangle />}
          danger={data.low_stock_count > 0}
          trend={data.low_stock_count > 0 ? 'Revisar reposição hoje' : 'Dentro do mínimo'}
        />
        <Metric label="Entradas do mês" value={money(data.monthly_entries)} icon={<Upload />} trend={formatTrend(entriesTrend, 'vs. período anterior')} tone={entriesTrend > 0 ? 'positive' : 'neutral'} />
        <Metric label="Saídas do mês" value={money(data.monthly_outputs)} icon={<Download />} trend={formatTrend(outputsTrend, 'vs. período anterior')} tone={outputsTrend > 0 ? 'positive' : 'neutral'} />
      </div>
      <section className="grid-two">
        <div className="panel min-h-[348px]">
          <div className="mb-5 flex items-start justify-between gap-4">
            <div>
              <h2 className="mb-1">Movimentações recentes</h2>
              <p className="!mb-0 text-sm text-zinc-400">Valor total movimentado nos últimos 7 dias.</p>
            </div>
          </div>
          <MovementLineChart data={chart} />
        </div>
        <div className="grid gap-3">
          <div className="panel !mb-0">
            <h2>Produtos mais vendidos</h2>
            <TopSellersList items={topSellers} />
          </div>
          <QuickActions onOutput={() => navigate('/movimentacoes')} onInput={() => navigate('/movimentacoes')} />
        </div>
      </section>
      <section className="panel">
        <h2>Alertas de estoque</h2>
        <div className="table-wrap">
          <table><tbody>{lowStock.length === 0 ? <tr><td>Nenhum produto abaixo do mínimo.</td></tr> : lowStock.map(p => (
            <tr className="danger-row" key={p.id}><td>{p.name}</td><td>{p.category}</td><td>{p.quantity} / mínimo {p.min_stock}</td></tr>
          ))}</tbody></table>
        </div>
      </section>
    </PageTitle>
  );
}

function movementTrend(chart: DashboardData['chart'], key: 'entries' | 'outputs') {
  if (chart.length < 2) return 0;
  const midpoint = Math.max(1, Math.floor(chart.length / 2));
  const previous = chart.slice(0, midpoint).reduce((sum, item) => sum + item[key], 0);
  const current = chart.slice(midpoint).reduce((sum, item) => sum + item[key], 0);
  if (previous === 0) return current > 0 ? 100 : 0;
  return Math.round(((current - previous) / previous) * 100);
}

function formatTrend(value: number, suffix: string) {
  const sign = value > 0 ? '+' : '';
  return `${sign}${value}% ${suffix}`;
}

function MovementLineChart({ data }: { data: DashboardData['chart'] }) {
  const [activeIndex, setActiveIndex] = useState<number | null>(null);
  const width = 760;
  const height = 246;
  const padding = { top: 18, right: 24, bottom: 36, left: 36 };
  const max = Math.max(1, ...data.map((item) => Math.max(item.entries, item.outputs)));
  const points = (key: 'entries' | 'outputs') => data.map((item, index) => {
    const innerWidth = width - padding.left - padding.right;
    const innerHeight = height - padding.top - padding.bottom;
    const x = padding.left + (data.length === 1 ? innerWidth / 2 : (index / (data.length - 1)) * innerWidth);
    const y = padding.top + innerHeight - (item[key] / max) * innerHeight;
    return { x, y, value: item[key], day: item.day };
  });
  const entries = points('entries');
  const outputs = points('outputs');
  const pathFor = (items: typeof entries) => items.map((point, index) => `${index === 0 ? 'M' : 'L'} ${point.x} ${point.y}`).join(' ');
  const active = activeIndex === null ? null : { entry: entries[activeIndex], raw: data[activeIndex] };

  if (!data.length) {
    return <div className="grid h-[246px] place-items-center rounded-lg border border-zinc-800 bg-zinc-950 text-sm text-zinc-400">Sem movimentações registradas</div>;
  }

  return (
    <div className="relative">
      <div className="absolute left-3 top-2 z-10 flex items-center gap-3 rounded-md border border-zinc-800 bg-zinc-950/90 px-3 py-2 text-xs font-bold text-zinc-300 shadow-soft backdrop-blur">
        <span className="inline-flex items-center gap-2"><i className="h-2 w-2 rounded-full bg-zinc-200" />Entradas</span>
        <span className="inline-flex items-center gap-2"><i className="h-2 w-2 rounded-full bg-brand" />Saídas</span>
      </div>
      {active && (
        <div
          className="pointer-events-none absolute z-20 rounded-md border border-zinc-700 bg-zinc-950 px-3 py-2 text-xs shadow-soft"
          style={{ left: `${(active.entry.x / width) * 100}%`, top: `${Math.max(14, active.entry.y - 74)}px`, transform: 'translateX(-50%)' }}
        >
          <strong className="mb-1 block text-zinc-100">{active.raw.day.slice(5).replace('-', '/')}</strong>
          <span className="block text-zinc-300">Entradas: {money(active.raw.entries)}</span>
          <span className="block text-brand">Saídas: {money(active.raw.outputs)}</span>
        </div>
      )}
      <svg viewBox={`0 0 ${width} ${height}`} className="h-[246px] w-full overflow-visible" role="img" aria-label="Gráfico de entradas e saídas">
        {Array.from({ length: 4 }).map((_, index) => {
          const y = padding.top + ((height - padding.top - padding.bottom) / 3) * index;
          return <line key={index} x1={padding.left} x2={width - padding.right} y1={y} y2={y} stroke="#27272A" strokeDasharray="4 8" />;
        })}
        <path d={pathFor(entries)} fill="none" stroke="#E4E4E7" strokeWidth="3" strokeLinecap="round" strokeLinejoin="round" />
        <path d={pathFor(outputs)} fill="none" stroke="#E11D48" strokeWidth="3" strokeLinecap="round" strokeLinejoin="round" />
        {data.map((item, index) => (
          <g key={item.day} onMouseEnter={() => setActiveIndex(index)} onMouseLeave={() => setActiveIndex(null)} className="cursor-crosshair">
            <rect x={index === 0 ? 0 : entries[index].x - 44} y="0" width={88} height={height} fill="transparent" />
            <circle cx={entries[index].x} cy={entries[index].y} r={activeIndex === index ? 5 : 3.5} fill="#E4E4E7" stroke="#09090B" strokeWidth="2" />
            <circle cx={outputs[index].x} cy={outputs[index].y} r={activeIndex === index ? 5 : 3.5} fill="#E11D48" stroke="#09090B" strokeWidth="2" />
            <text x={entries[index].x} y={height - 10} textAnchor="middle" fill="#A1A1AA" fontSize="12" fontWeight="700">{item.day.slice(5).replace('-', '/')}</text>
          </g>
        ))}
      </svg>
    </div>
  );
}

function TopSellersList({ items }: { items: DashboardData['top_sellers'] }) {
  const max = Math.max(1, ...items.map((item) => item.quantity));
  if (!items.length) return <p className="!mb-0 rounded-lg border border-zinc-800 bg-zinc-950 p-3 text-sm text-zinc-400">Sem vendas registradas</p>;
  return (
    <ul className="grid gap-3">
      {items.map((item) => {
        const percent = Math.max(8, (item.quantity / max) * 100);
        return (
          <li key={item.product_name} className="rounded-lg border border-zinc-800 bg-zinc-950 p-3">
            <div className="mb-2 flex items-center justify-between gap-3">
              <strong className="min-w-0 truncate text-sm text-zinc-100">{item.product_name}</strong>
              <span className="shrink-0 text-sm font-black text-zinc-100">{item.quantity} un.</span>
            </div>
            <div className="h-1.5 overflow-hidden rounded-full bg-brand/20">
              <div className="h-full rounded-full bg-brand" style={{ width: `${percent}%` }} />
            </div>
          </li>
        );
      })}
    </ul>
  );
}

function QuickActions({ onOutput, onInput }: { onOutput: () => void; onInput: () => void }) {
  const actions = [
    { label: 'Nova Saída', hint: 'Baixar venda no balcão', key: 'F1', icon: <ShoppingCart size={17} />, onClick: onOutput },
    { label: 'Nova Entrada', hint: 'Registrar reposição', key: 'F2', icon: <PackagePlus size={17} />, onClick: onInput },
  ];
  return (
    <div className="panel !mb-0 !p-3">
      <div className="grid gap-2">
        {actions.map((action) => (
          <button key={action.key} onClick={action.onClick} className="flex min-h-[54px] items-center justify-between gap-3 rounded-lg border border-zinc-800 bg-zinc-950 px-3 text-left transition hover:border-brand/50 hover:bg-brand/5">
            <span className="flex items-center gap-3">
              <span className="grid h-9 w-9 place-items-center rounded-md bg-zinc-900 text-brand">{action.icon}</span>
              <span>
                <strong className="block text-sm text-zinc-100">{action.label}</strong>
                <small className="text-xs font-semibold text-zinc-400">{action.hint}</small>
              </span>
            </span>
            <kbd className="rounded border border-zinc-700 bg-zinc-800 px-1.5 py-0.5 font-mono text-xs font-bold text-zinc-300">{action.key}</kbd>
          </button>
        ))}
      </div>
    </div>
  );
}

function Products({ toast }: { toast: (m: string) => void }) {
  const [res, setRes] = useState<{ items: Product[]; total: number; categories: string[] }>({ items: [], total: 0, categories: [] });
  const [search, setSearch] = useState('');
  const [category, setCategory] = useState('');
  const [page, setPage] = useState(1);
  const [sortBy, setSortBy] = useState('name');
  const [sortDir, setSortDir] = useState('asc');
  const [editing, setEditing] = useState<Product | null>(null);
  const [loading, setLoading] = useState(true);
  const load = async () => {
    setLoading(true);
    try { setRes(await api.ListProducts({ search, category, page, page_size: 10, sort_by: sortBy, sort_dir: sortDir })); }
    catch (e: any) { toast(e.message); }
    finally { setLoading(false); }
  };
  useEffect(() => { const t = setTimeout(load, 180); return () => clearTimeout(t); }, [search, category, page, sortBy, sortDir]);
  const sort = (field: string) => { setSortBy(field); setSortDir(sortBy === field && sortDir === 'asc' ? 'desc' : 'asc'); };
  const totalPages = Math.max(1, Math.ceil(res.total / 10));
  return (
    <PageTitle title="Produtos" subtitle="Cadastro, pesquisa e controle de estoque mínimo.">
      <Toolbar>
        <div className="search"><Search size={18} /><input placeholder="Buscar produto, código ou fornecedor" value={search} onChange={(e) => { setPage(1); setSearch(e.target.value); }} /></div>
        <select value={category} onChange={(e) => { setPage(1); setCategory(e.target.value); }}><option value="">Todas as categorias</option>{res.categories.map(c => <option key={c}>{c}</option>)}</select>
        <button className="primary" onClick={() => setEditing(emptyProduct)}><Plus size={18} /> Produto</button>
      </Toolbar>
      <ProductTable items={res.items} loading={loading} sort={sort} edit={setEditing} remove={async (id) => {
        if (!confirm('Excluir este produto?')) return;
        try { await api.DeleteProduct(id); notifyDataChanged(); toast('Produto excluído'); load(); } catch (e: any) { toast(e.message); }
      }} />
      <div className="pager"><button disabled={page === 1} onClick={() => setPage(page - 1)}>Anterior</button><span>{page} / {totalPages}</span><button disabled={page === totalPages} onClick={() => setPage(page + 1)}>Próxima</button></div>
      {editing && <ProductModal product={editing} onClose={() => setEditing(null)} onSave={async (p) => { await api.SaveProduct(p); notifyDataChanged(); toast('Produto salvo'); setEditing(null); load(); }} />}
    </PageTitle>
  );
}

function ProductTable({ items, loading, sort, edit, remove }: { items: Product[]; loading: boolean; sort: (f: string) => void; edit: (p: Product) => void; remove: (id: number) => void }) {
  const headers = [['name', 'Produto'], ['category', 'Categoria'], ['quantity', 'Estoque'], ['cost_price', 'Custo'], ['sale_price', 'Venda'], ['created_at', 'Cadastro']];
  return (
    <div className="panel table-wrap">
      <table>
        <thead><tr>{headers.map(([field, label]) => <th key={field} onClick={() => sort(field)}>{label}<ChevronsUpDown size={14} /></th>)}<th /></tr></thead>
        <tbody>{loading ? Array.from({ length: 6 }).map((_, i) => <tr key={i}><td colSpan={6}><div className="skeleton-line" /></td></tr>) : items.map(p => (
          <tr key={p.id} className={p.quantity <= p.min_stock ? 'danger-row' : ''}>
            <td><strong>{p.name}</strong><small>{p.barcode || 'Sem código'}</small></td><td>{p.category}</td><td>{p.quantity} un.</td><td>{money(p.cost_price)}</td><td>{money(p.sale_price)}</td><td>{p.created_at}</td>
            <td className="actions"><button onClick={() => edit(p)}>Editar</button><button className="icon danger" onClick={() => remove(p.id)}><Trash2 size={16} /></button></td>
          </tr>
        ))}</tbody>
      </table>
    </div>
  );
}

function ProductModal({ product, onClose, onSave }: { product: Product; onClose: () => void; onSave: (p: Product) => Promise<void> }) {
  const [form, setForm] = useState(product);
  const [costPrice, setCostPrice] = useState(formatMoneyInput(product.cost_price));
  const [salePrice, setSalePrice] = useState(formatMoneyInput(product.sale_price));
  const [saving, setSaving] = useState(false);
  const set = (key: keyof Product, value: string | number) => setForm({ ...form, [key]: value });
  return (
    <div className="modal-backdrop"><form className="modal" onSubmit={async (e) => { e.preventDefault(); setSaving(true); await onSave({ ...form, cost_price: parseMoneyInput(costPrice), sale_price: parseMoneyInput(salePrice) }); setSaving(false); }}>
      <header><h2>{form.id ? 'Editar produto' : 'Novo produto'}</h2><button type="button" className="icon" onClick={onClose}><X /></button></header>
      <div className="form-grid">
        <label>Nome<input required value={form.name} onChange={(e) => set('name', e.target.value)} /></label>
        <label>Categoria<input required value={form.category} onChange={(e) => set('category', e.target.value)} /></label>
        <label>Código de barras<input value={form.barcode} onChange={(e) => set('barcode', e.target.value)} /></label>
        <label>Fornecedor<input value={form.supplier} onChange={(e) => set('supplier', e.target.value)} /></label>
        <label>Preço de custo<input inputMode="decimal" value={costPrice} onChange={(e) => setCostPrice(e.target.value)} onBlur={() => setCostPrice(formatMoneyInput(parseMoneyInput(costPrice)))} placeholder="0,00" /></label>
        <label>Preço de venda<input inputMode="decimal" value={salePrice} onChange={(e) => setSalePrice(e.target.value)} onBlur={() => setSalePrice(formatMoneyInput(parseMoneyInput(salePrice)))} placeholder="0,00" /></label>
        <label>Quantidade<input type="number" value={form.quantity} onChange={(e) => set('quantity', Number(e.target.value))} /></label>
        <label>Estoque mínimo<input type="number" value={form.min_stock} onChange={(e) => set('min_stock', Number(e.target.value))} /></label>
      </div>
      <label>Descrição<textarea value={form.description} onChange={(e) => set('description', e.target.value)} /></label>
      <footer><button type="button" onClick={onClose}>Cancelar</button><button className="primary" disabled={saving}><Save size={18} /> Salvar</button></footer>
    </form></div>
  );
}

function Movements({ toast }: { toast: (m: string) => void }) {
  const [products, setProducts] = useState<Product[]>([]);
  const [items, setItems] = useState<Movement[]>([]);
  const [form, setForm] = useState({ product_id: 0, type: 'entrada', quantity: 1, observation: '', responsible: 'admin' });
  const load = async () => {
    const p = await api.ListProducts({ page: 1, page_size: 100, sort_by: 'name', sort_dir: 'asc' });
    setProducts(p.items); setItems(await api.ListMovements());
  };
  useEffect(() => { load().catch((e) => toast(e.message)); }, []);
  return (
    <PageTitle title="Movimentações" subtitle="Registre entradas e saídas com validação automática de estoque.">
      <form className="panel movement-form" onSubmit={async (e) => { e.preventDefault(); try { await api.CreateMovement({ ...form, product_id: Number(form.product_id), quantity: Number(form.quantity) }); notifyDataChanged(); toast('Movimentação registrada'); load(); } catch (err: any) { toast(err.message); } }}>
        <select required value={form.product_id} onChange={(e) => setForm({ ...form, product_id: Number(e.target.value) })}><option value={0}>Selecione o produto</option>{products.map(p => <option value={p.id} key={p.id}>{p.name} ({p.quantity} un.)</option>)}</select>
        <select value={form.type} onChange={(e) => setForm({ ...form, type: e.target.value })}><option value="entrada">Entrada</option><option value="saida">Saída</option></select>
        <input type="number" min={1} value={form.quantity} onChange={(e) => setForm({ ...form, quantity: Number(e.target.value) })} />
        <input placeholder="Responsável" value={form.responsible} onChange={(e) => setForm({ ...form, responsible: e.target.value })} />
        <input placeholder="Observação" value={form.observation} onChange={(e) => setForm({ ...form, observation: e.target.value })} />
        <button className="primary"><Plus size={18} /> Registrar</button>
      </form>
      <div className="panel table-wrap"><table><thead><tr><th>Data</th><th>Produto</th><th>Tipo</th><th>Qtd.</th><th>Responsável</th><th>Obs.</th></tr></thead><tbody>{items.map(m => <tr key={m.id}><td>{m.created_at}</td><td>{m.product_name}</td><td><span className={`pill ${m.type}`}>{m.type}</span></td><td>{m.quantity}</td><td>{m.responsible}</td><td>{m.observation}</td></tr>)}</tbody></table></div>
    </PageTitle>
  );
}

function Reports({ toast }: { toast: (m: string) => void }) {
  const [filters, setFilters] = useState({ type: 'estoque', format: 'csv', from_date: '', to_date: '' });
  async function exportReport() {
    try { const path = await api.ExportReport(filters); toast(`Relatório salvo: ${path}`); } catch (e: any) { toast(e.message); }
  }
  return (
    <PageTitle title="Relatórios" subtitle="Exporte estoque, movimentações e vendas em CSV, Excel ou PDF.">
      <div className="panel report-grid">
        <label>Relatório<select value={filters.type} onChange={(e) => setFilters({ ...filters, type: e.target.value })}><option value="estoque">Estoque</option><option value="movimentacoes">Movimentações</option><option value="vendas">Vendas</option></select></label>
        <label>Formato<select value={filters.format} onChange={(e) => setFilters({ ...filters, format: e.target.value })}><option value="csv">CSV</option><option value="excel">Excel</option><option value="pdf">PDF</option></select></label>
        <label>De<input type="date" value={filters.from_date} onChange={(e) => setFilters({ ...filters, from_date: e.target.value })} /></label>
        <label>Até<input type="date" value={filters.to_date} onChange={(e) => setFilters({ ...filters, to_date: e.target.value })} /></label>
        <button className="primary" onClick={exportReport}><Download size={18} /> Exportar</button>
      </div>
    </PageTitle>
  );
}

function SettingsPage({ toast }: { toast: (m: string) => void }) {
  const [settings, setSettings] = useState<Settings | null>(null);
  useEffect(() => { api.GetSettings().then(setSettings).catch((e) => toast(e.message)); }, []);
  if (!settings) return <Skeleton title="Configurações" />;
  const set = (key: keyof Settings, value: any) => setSettings({ ...settings, [key]: value });
  return (
    <PageTitle title="Configurações" subtitle="Preferências locais, backup e restauração do banco.">
      <div className="panel settings-grid">
        <label>Nome da academia<input value={settings.gym_name} onChange={(e) => set('gym_name', e.target.value)} /></label>
        <label>Logo<input value={settings.logo_path} onChange={(e) => set('logo_path', e.target.value)} placeholder="Caminho da imagem" /></label>
        <label>Tema<select value={settings.theme} onChange={(e) => set('theme', e.target.value)}><option value="dark">Escuro</option><option value="light">Claro</option></select></label>
        <label className="check"><input type="checkbox" checked={settings.auto_backup} onChange={(e) => set('auto_backup', e.target.checked)} /> Backup automático</label>
        <button className="primary" onClick={async () => { setSettings(await api.SaveSettings(settings)); toast('Configurações salvas'); }}><Save size={18} /> Salvar</button>
      </div>
      <div className="panel backup-actions">
        <button onClick={async () => { const p = await api.BackupDatabase(); toast(`Backup salvo: ${p}`); }}><Archive size={18} /> Fazer Backup</button>
        <button onClick={async () => { if (confirm('Restaurar backup e substituir o banco atual?')) { await api.RestoreBackup(); toast('Backup restaurado. Reinicie o sistema.'); } }}><RefreshCcw size={18} /> Restaurar Backup</button>
      </div>
    </PageTitle>
  );
}

function PageTitle({ title, subtitle, children }: { title: string; subtitle: string; children: React.ReactNode }) {
  return <><header className="page-title"><div><h1>{title}</h1><p>{subtitle}</p></div></header>{children}</>;
}
function Toolbar({ children }: { children: React.ReactNode }) { return <div className="toolbar">{children}</div>; }
function Metric({ label, value, icon, danger, trend, tone = 'neutral' }: {
  label: string; value: React.ReactNode; icon: React.ReactNode; danger?: boolean; trend: string; tone?: 'neutral' | 'positive';
}) {
  const trendClass = tone === 'positive' ? 'text-emerald-400' : 'text-zinc-400';
  return (
    <div className={`metric ${danger ? 'danger border-brand/40 bg-brand/5' : ''}`}>
      <span>{icon}</span>
      <small>{label}</small>
      <strong>{value}</strong>
      <em className={`not-italic text-xs font-bold ${danger ? 'text-brand' : trendClass}`}>{trend}</em>
    </div>
  );
}
function Skeleton({ title }: { title: string }) {
  return <PageTitle title={title} subtitle="Carregando dados..."><div className="panel">{Array.from({ length: 6 }).map((_, i) => <div className="skeleton-line" key={i} />)}</div></PageTitle>;
}

createRoot(document.getElementById('root')!).render(<App />);
