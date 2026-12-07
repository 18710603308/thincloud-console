"use strict";
/**
 * thincloud-console frontend.
 *
 * Plain TypeScript compiled to a single static JS bundle; no framework, no CDN,
 * no npm runtime. Talks to the local Go relay over JSON over loopback HTTP.
 */
const HISTORY_KEY = "thincloud-hist";
const HISTORY_MAX = 30;
const state = {
    profiles: {},
    session: null,
    currentSql: "",
    page: 1,
    lastResult: null,
    sortCol: null,
    sortDir: 1 | -1,
    treeDbs: [],
};
function $(id) {
    const el = document.getElementById(id);
    if (!el)
        throw new Error(`missing element #${id}`);
    return el;
}
// ---------------------------------------------------------------------------
// API
async function api(method, path, body) {
    const opts = { method, headers: {} };
    if (body !== undefined) {
        opts.headers = { "Content-Type": "application/json" };
        opts.body = JSON.stringify(body);
    }
    const resp = await fetch(path, opts);
    const data = (await resp.json().catch(() => ({ ok: false, error: "bad response" })));
    if (!resp.ok || data.ok === false) {
        throw new Error(data.error || resp.statusText);
    }
    return data;
}
function showError(msg) {
    const box = $("error-box");
    box.hidden = !msg;
    box.textContent = msg || "";
}
// ---------------------------------------------------------------------------
// profiles
async function loadProfiles() {
    const data = await api("GET", "/api/profiles");
    state.profiles = data.profiles || {};
    const sel = $("profile-select");
    sel.innerHTML = "";
    const names = Object.keys(state.profiles).sort();
    if (names.length === 0) {
        const opt = document.createElement("option");
        opt.value = "";
        opt.textContent = "(无配置)";
        sel.appendChild(opt);
        return;
    }
    for (const name of names) {
        const opt = document.createElement("option");
        opt.value = name;
        opt.textContent = name;
        sel.appendChild(opt);
    }
}
function bindProfileForm() {
    $("prof-form").addEventListener("submit", async (ev) => {
        ev.preventDefault();
        const fd = new FormData(ev.target);
        const name = String(fd.get("name") || "").trim();
        if (!name)
            return;
        const profile = {
            kind: "mysql",
            host: String(fd.get("host") || "").trim(),
            port: parseInt(String(fd.get("port") || "3306"), 10),
            user: String(fd.get("user") || "").trim(),
            password: String(fd.get("password") || ""),
            database: String(fd.get("database") || "").trim(),
        };
        try {
            await api("PUT", `/api/profiles/${encodeURIComponent(name)}`, profile);
            await loadProfiles();
            showError("");
        }
        catch (e) {
            showError(e.message);
        }
    });
    $("btn-delete-profile").addEventListener("click", async () => {
        const name = $("profile-select").value;
        if (!name)
            return;
        if (!window.confirm(`删除配置 ${name}？`))
            return;
        try {
            await api("DELETE", `/api/profiles/${encodeURIComponent(name)}`);
            await loadProfiles();
        }
        catch (e) {
            showError(e.message);
        }
    });
}
// ---------------------------------------------------------------------------
// session
async function connect() {
    const name = $("profile-select").value;
    if (!name) {
        showError("请先选择或新建配置");
        return;
    }
    try {
        const data = await api("POST", "/api/sessions", { profile_name: name });
        state.session = data.session;
        $("status").textContent = `已连接 · ${data.kind} ${data.database || ""}`;
        $("status").classList.add("on");
        $("btn-disconnect").hidden = false;
        $("btn-export").disabled = false;
        showError("");
        await loadDatabases();
    }
    catch (e) {
        showError(e.message);
    }
}
async function disconnect() {
    if (state.session) {
        try {
            await api("DELETE", `/api/sessions/${state.session}`);
        }
        catch (_a) {
            /* ignore */
        }
    }
    state.session = null;
    state.lastResult = null;
    $("status").textContent = "未连接";
    $("status").classList.remove("on");
    $("btn-disconnect").hidden = true;
    $("btn-export").disabled = true;
    $("tree").innerHTML = '<div class="empty">连接后显示库表</div>';
    $("results").innerHTML = '<div class="empty">暂无结果</div>';
}
// ---------------------------------------------------------------------------
// schema tree
async function loadDatabases() {
    const data = await api("GET", `/api/sessions/${state.session}/databases`);
    state.treeDbs = data.databases || [];
    renderTree();
}
function renderTree() {
    const filter = $("tree-filter").value.trim().toLowerCase();
    const tree = $("tree");
    tree.innerHTML = "";
    const ul = document.createElement("ul");
    for (const db of state.treeDbs) {
        if (filter && !db.toLowerCase().includes(filter))
            continue;
        const li = document.createElement("li");
        const node = document.createElement("div");
        node.className = "node";
        node.textContent = "▸ " + db;
        const child = document.createElement("ul");
        child.hidden = true;
        node.addEventListener("click", () => {
            child.hidden = !child.hidden;
            if (!child.dataset.loaded) {
                void loadTables(db, child);
                child.dataset.loaded = "1";
            }
        });
        li.appendChild(node);
        li.appendChild(child);
        ul.appendChild(li);
    }
    tree.appendChild(ul);
}
async function loadTables(db, container) {
    const filter = $("tree-filter").value.trim().toLowerCase();
    const data = await api("GET", `/api/sessions/${state.session}/tables?schema=${encodeURIComponent(db)}`);
    for (const t of data.tables || []) {
        if (filter && !t.name.toLowerCase().includes(filter))
            continue;
        const li = document.createElement("li");
        const node = document.createElement("div");
        node.className = "node";
        node.innerHTML = `▫ ${escapeHtml(t.name)} <span class="meta">${escapeHtml(t.type)}</span>`;
        const cols = document.createElement("ul");
        cols.hidden = true;
        node.addEventListener("click", () => {
            cols.hidden = !cols.hidden;
            if (!cols.dataset.loaded) {
                void loadColumns(db, t.name, cols);
                cols.dataset.loaded = "1";
            }
        });
        node.addEventListener("dblclick", () => {
            const sql = `SELECT * FROM \`${db}\`.\`${t.name}\` LIMIT 100;`;
            $("sql").value = sql;
            void runQuery(1);
        });
        li.appendChild(node);
        li.appendChild(cols);
        container.appendChild(li);
    }
}
async function loadColumns(db, table, container) {
    const data = await api("GET", `/api/sessions/${state.session}/columns?schema=${encodeURIComponent(db)}&table=${encodeURIComponent(table)}`);
    for (const c of data.columns || []) {
        const li = document.createElement("li");
        li.className = "col";
        const parts = [`${c.name} · ${c.type}`];
        if (c.key)
            parts.push(`key=${c.key}`);
        if (c.nullable === "YES")
            parts.push("null");
        if (c.comment)
            parts.push(c.comment);
        li.textContent = parts.join(" · ");
        container.appendChild(li);
    }
}
function escapeHtml(s) {
    return s.replace(/[&<>"']/g, (ch) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[ch] || ch);
}
// ---------------------------------------------------------------------------
// history
function pushHistory(sql) {
    let hist = [];
    try {
        hist = JSON.parse(localStorage.getItem(HISTORY_KEY) || "[]");
    }
    catch (_a) {
        hist = [];
    }
    hist = [sql, ...hist.filter((s) => s !== sql)].slice(0, HISTORY_MAX);
    localStorage.setItem(HISTORY_KEY, JSON.stringify(hist));
    const sel = $("history");
    sel.innerHTML = '<option value="">历史记录…</option>';
    for (const s of hist) {
        const opt = document.createElement("option");
        opt.value = s;
        opt.textContent = s.length > 60 ? s.slice(0, 60) + "…" : s;
        sel.appendChild(opt);
    }
}
// ---------------------------------------------------------------------------
// query & results
async function runQuery(page) {
    if (!state.session) {
        showError("请先连接数据库");
        return;
    }
    const sql = $("sql").value.trim();
    if (!sql) {
        showError("请输入 SQL");
        return;
    }
    state.currentSql = sql;
    state.page = page || 1;
    state.sortCol = null;
    showError("");
    try {
        const data = await api("POST", `/api/sessions/${state.session}/query`, {
            sql,
            page: state.page,
            page_size: parseInt($("page-size").value, 10),
        });
        state.lastResult = data.result;
        pushHistory(sql);
        renderResult();
    }
    catch (e) {
        showError(e.message);
    }
}
function visibleRows() {
    const r = state.lastResult;
    if (!r)
        return [];
    let rows = [...r.rows];
    const filter = $("row-filter").value.trim().toLowerCase();
    if (filter) {
        rows = rows.filter((row) => r.columns.some((col) => { var _a; return String((_a = row[col]) !== null && _a !== void 0 ? _a : "").toLowerCase().includes(filter); }));
    }
    if (state.sortCol) {
        const col = state.sortCol;
        const dir = state.sortDir;
        rows.sort((a, b) => {
            const av = a[col];
            const bv = b[col];
            if (av === null || av === undefined)
                return -1;
            if (bv === null || bv === undefined)
                return 1;
            if (typeof av === "number" && typeof bv === "number")
                return (av - bv) * dir;
            return String(av).localeCompare(String(bv)) * dir;
        });
    }
    return rows;
}
function renderResult() {
    const r = state.lastResult;
    const box = $("results");
    if (!r)
        return;
    if (r.columns.length === 0) {
        box.innerHTML = '<div class="empty">语句执行成功，无结果集</div>';
    }
    else {
        const rows = visibleRows();
        const table = document.createElement("table");
        table.className = "grid";
        const thead = document.createElement("thead");
        const trh = document.createElement("tr");
        for (const col of r.columns) {
            const th = document.createElement("th");
            th.textContent = col;
            if (state.sortCol === col)
                th.classList.add("sorted");
            th.addEventListener("click", () => {
                if (state.sortCol === col) {
                    state.sortDir = state.sortDir === 1 ? -1 : 1;
                }
                else {
                    state.sortCol = col;
                    state.sortDir = 1;
                }
                renderResult();
            });
            trh.appendChild(th);
        }
        thead.appendChild(trh);
        table.appendChild(thead);
        const tbody = document.createElement("tbody");
        for (const row of rows) {
            const tr = document.createElement("tr");
            for (const col of r.columns) {
                const td = document.createElement("td");
                const v = row[col];
                if (v === null || v === undefined) {
                    td.className = "null";
                    td.textContent = "NULL";
                }
                else {
                    td.textContent = typeof v === "object" ? JSON.stringify(v) : String(v);
                }
                tr.appendChild(td);
            }
            tbody.appendChild(tr);
        }
        table.appendChild(tbody);
        box.innerHTML = "";
        box.appendChild(table);
    }
    const totalPages = Math.max(1, Math.ceil(r.total / r.page_size));
    $("st-session").textContent = `session ${state.session.slice(0, 8)}`;
    $("st-rows").textContent = `共 ${r.total} 行`;
    $("st-time").textContent = `${r.duration_ms} ms`;
    $("st-page").textContent = `第 ${r.page}/${totalPages} 页`;
    $("btn-prev").disabled = r.page <= 1;
    $("btn-next").disabled = r.page >= totalPages;
}
function bindQueryControls() {
    $("btn-run").addEventListener("click", () => void runQuery(1));
    $("sql").addEventListener("keydown", (ev) => {
        if ((ev.ctrlKey || ev.metaKey) && ev.key === "Enter") {
            ev.preventDefault();
            void runQuery(1);
        }
    });
    $("history").addEventListener("change", (ev) => {
        const v = ev.target.value;
        if (v)
            $("sql").value = v;
    });
    $("row-filter").addEventListener("input", () => {
        if (state.lastResult)
            renderResult();
    });
    $("btn-prev").addEventListener("click", () => void runQuery(state.page - 1));
    $("btn-next").addEventListener("click", () => void runQuery(state.page + 1));
    $("btn-export").addEventListener("click", () => {
        if (!state.session || !state.currentSql)
            return;
        const url = `/api/sessions/${state.session}/export?sql=${encodeURIComponent(state.currentSql)}`;
        window.open(url, "_blank");
    });
    $("tree-filter").addEventListener("input", renderTree);
}
// ---------------------------------------------------------------------------
// init
async function init() {
    bindProfileForm();
    bindQueryControls();
    $("btn-connect").addEventListener("click", () => void connect());
    $("btn-disconnect").addEventListener("click", () => void disconnect());
    try {
        await loadProfiles();
    }
    catch (e) {
        showError(e.message);
    }
}
void init();
