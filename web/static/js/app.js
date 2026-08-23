// 虚构城市生成器 - 前端 SPA
const $ = (id) => document.getElementById(id);
const apiBase = "/api/v1";

// ---- 工具 ----
function getToken() { return localStorage.getItem("cg_token") || ""; }
function setToken(t) { t ? localStorage.setItem("cg_token", t) : localStorage.removeItem("cg_token"); }
function getUser() {
  const u = localStorage.getItem("cg_user");
  return u ? JSON.parse(u) : null;
}
function setUser(u) { u ? localStorage.setItem("cg_user", JSON.stringify(u)) : localStorage.removeItem("cg_user"); }

async function req(path, opts = {}) {
  const headers = { "Content-Type": "application/json", ...(opts.headers || {}) };
  const token = getToken();
  if (token) headers["Authorization"] = "Bearer " + token;
  try {
    const r = await fetch(apiBase + path, { ...opts, headers });
    const ct = r.headers.get("content-type") || "";
    if (ct.includes("application/json")) {
      const body = await r.json();
      if (!r.ok) throw new Error(body.msg || ("HTTP " + r.status));
      return body;
    }
    return await r.text();
  } catch (e) {
    throw new Error(e.message || "网络异常");
  }
}

function toast(msg, isErr) {
  const t = $("toast");
  t.textContent = msg;
  t.className = "toast" + (isErr ? " err" : "");
  setTimeout(() => t.classList.add("hidden"), 2400);
}

function tryParseJSON(s) {
  if (!s) return null;
  try { return JSON.parse(s); } catch { return null; }
}
function arr(s) { return tryParseJSON(s) || []; }
function obj(s) { return tryParseJSON(s) || {}; }

const styleName = { medieval: "中世纪", cyberpunk: "赛博朋克", steampunk: "蒸汽朋克", modern: "现代" };
const moduleMeta = {
  overview: ["城市概况", "motto,founded_year,population,area,aliases"],
  history: ["历史脉络", "history"],
  geography: ["地理环境", "terrain,climate,rivers,resources"],
  districts: ["行政区划", "districts"],
  landmarks: ["著名地标", "landmarks"],
  residents: ["居民特征", "residents"],
  economy: ["经济产业", "economy"],
  transport: ["交通网络", "transport"],
  social_classes: ["社会阶层", "social_classes"],
  current_conflicts: ["当前冲突", "current_conflicts"],
  atmosphere: ["城市氛围", "atmosphere"],
};

// ---- 状态 ----
let state = { view: "auth", page: 1, city: null, compare: [], detailId: null, isRegister: false };

// ---- 路由 ----
function render() {
  const app = $("app");
  app.innerHTML = "";
  const logged = !!getToken();
  renderNav(logged);
  renderUserbox(logged);
  if (!logged) { renderAuth(); return; }
  if (state.view === "generate" || state.view === "list" || state.view === "compare-view") {
    renderHome();
  } else if (state.view === "detail") {
    renderDetail();
  }
}

function renderNav(logged) {
  const nav = $("nav");
  nav.innerHTML = "";
  if (!logged) return;
  const items = [
    { id: "generate", label: "生成" },
    { id: "list", label: "城市集合" },
  ];
  items.forEach(it => {
    const a = document.createElement("a");
    a.textContent = it.label;
    a.className = state.view === it.id ? "active" : "";
    a.onclick = () => { state.view = it.id; render(); };
    nav.appendChild(a);
  });
}

function renderUserbox(logged) {
  const ub = $("userbox");
  if (!logged) { ub.innerHTML = ""; return; }
  const u = getUser();
  ub.innerHTML = `<span>👤 ${u ? u.username : ""}</span><button id="logout">退出</button>`;
  $("logout").onclick = () => { setToken(""); setUser(""); state.view = "auth"; render(); };
}

// ---- 登录/注册 ----
function renderAuth() {
  $("app").appendChild($("tpl-auth").content.cloneNode(true));
  $("auth-toggle").onclick = () => {
    state.isRegister = !state.isRegister;
    $("auth-title").textContent = state.isRegister ? "注册" : "登录";
    $("auth-nickname").classList.toggle("hidden", !state.isRegister);
    $("auth-submit").textContent = state.isRegister ? "注册" : "登录";
    $("auth-toggle").textContent = state.isRegister ? "已有账号？去登录 →" : "还没有账号？去注册 →";
  };
  $("auth-submit").onclick = async () => {
    const username = $("auth-username").value.trim();
    const password = $("auth-password").value;
    const nickname = $("auth-nickname").value.trim();
    const path = state.isRegister ? "/auth/register" : "/auth/login";
    const body = state.isRegister ? { username, password, nickname } : { username, password };
    try {
      const r = await req(path, { method: "POST", body: JSON.stringify(body) });
      if (state.isRegister) {
        $("auth-hint").textContent = "注册成功，请登录";
        $("auth-hint").style.color = "#3dd6c0";
        state.isRegister = false;
        renderAuthViewAgain();
        return;
      }
      const d = r.data;
      setToken(d.token);
      setUser({ id: d.id, username: d.username, nickname: d.nickname });
      state.view = "generate";
      render();
    } catch (e) {
      $("auth-hint").textContent = e.message;
      $("auth-hint").style.color = "#ef4444";
    }
  };
}
function renderAuthViewAgain() { state.view = "auth"; render(); }

// ---- 首页：生成 + 列表 ----
function renderHome() {
  renderGenerate();
  renderList();
}
function renderGenerate() {
  $("app").appendChild($("tpl-generate").content.cloneNode(true));
  $("gen-btn").onclick = async () => {
    const name = $("gen-name").value.trim();
    const style = $("gen-style").value;
    const seedStr = $("gen-seed").value.trim();
    const seed = seedStr ? parseInt(seedStr, 10) : 0;
    if (!name) { $("gen-hint").textContent = "请填写城市名称"; return; }
    $("gen-hint").textContent = "生成中...";
    try {
      const r = await req("/cities/generate", { method: "POST", body: JSON.stringify({ name, style, seed }) });
      toast("生成成功：" + r.data.name);
      state.view = "detail";
      state.detailId = r.data.id;
      render();
    } catch (e) {
      $("gen-hint").textContent = e.message;
    }
  };
}

let listTimer = null;
function renderList() {
  $("app").appendChild($("tpl-list").content.cloneNode(true));
  $("list-search").onclick = () => { state.page = 1; loadList(); };
  $("list-random").onclick = async () => {
    try {
      const r = await req("/cities/random");
      state.view = "detail"; state.detailId = r.data.id; render();
    } catch (e) { toast(e.message, true); }
  };
  $("list-keyword").oninput = () => {
    clearTimeout(listTimer);
    listTimer = setTimeout(() => { state.page = 1; loadList(); }, 350);
  };
  $("list-style").onchange = () => { state.page = 1; loadList(); };
  $("compare-go").onclick = loadCompare;
  $("compare-clear").onclick = () => { state.compare = []; updateCompareBar(); };
  loadList();
}

async function loadList() {
  const keyword = $("list-keyword").value.trim();
  const style = $("list-style").value;
  const grid = $("city-grid");
  grid.innerHTML = `<div class="loader">加载中…</div>`;
  try {
    const r = await req(`/cities?page=${state.page}&size=12&style=${encodeURIComponent(style)}&keyword=${encodeURIComponent(keyword)}`);
    const { list, total, page, size } = r.data;
    if (!list.length) { grid.innerHTML = `<div class="empty">还没有城市，去生成一个吧</div>`; $("pager").innerHTML = ""; return; }
    grid.innerHTML = "";
    list.forEach(c => grid.appendChild(cityCard(c)));
    renderPager(page, size, total);
  } catch (e) {
    grid.innerHTML = `<div class="empty">${e.message}</div>`;
  }
}

function cityCard(c) {
  const div = document.createElement("div");
  div.className = "card";
  const aliases = arr(c.aliases);
  const tags = arr(c.tags);
  const checked = state.compare.includes(c.id);
  div.innerHTML = `
    <input class="card-check" type="checkbox" ${checked ? "checked" : ""} />
    <h3>${c.name} <span class="badge ${c.style}">${styleName[c.style] || c.style}</span></h3>
    <div class="aliases">${aliases.join(" · ") || "（无别名）"}</div>
    <div class="row"><span>${c.population || "人口未知"}</span><span>${c.area || ""}</span></div>
    <div class="row" style="margin-top:6px"><span>${(tags[0] || "")}</span></div>`;
  div.onclick = (e) => {
    if (e.target.type === "checkbox") {
      if (e.target.checked) { state.compare.push(c.id); if (state.compare.length > 5) state.compare.shift(); }
      else { state.compare = state.compare.filter(id => id !== c.id); }
      updateCompareBar();
      return;
    }
    state.view = "detail"; state.detailId = c.id; render();
  };
  return div;
}

function renderPager(page, size, total) {
  const pages = Math.ceil(total / size);
  const p = $("pager");
  p.innerHTML = "";
  if (pages <= 1) return;
  for (let i = 1; i <= pages; i++) {
    const b = document.createElement("button");
    b.className = "btn" + (i === page ? " primary" : "");
    b.textContent = i;
    b.onclick = () => { state.page = i; loadList(); };
    p.appendChild(b);
  }
}

function updateCompareBar() {
  const bar = $("compare-bar");
  if (state.compare.length >= 2) {
    bar.classList.remove("hidden");
    $("compare-info").textContent = `已选 ${state.compare.length} 个城市（最多5个）`;
  } else {
    bar.classList.add("hidden");
  }
}

async function loadCompare() {
  if (state.compare.length < 2) { toast("至少选择两个城市", true); return; }
  try {
    const r = await req(`/cities/compare?ids=${state.compare.join(",")}`);
    renderCompare(r.data);
  } catch (e) { toast(e.message, true); }
}

function renderCompare(list) {
  const app = $("app");
  app.innerHTML = "";
  const sec = document.createElement("section");
  sec.className = "panel";
  const back = document.createElement("button");
  back.className = "btn"; back.textContent = "← 返回";
  back.onclick = () => { state.view = "list"; render(); };
  sec.appendChild(back);
  const h = document.createElement("h2"); h.textContent = "城市对比"; sec.appendChild(h);
  const fields = [["name", "名称"], ["style", "风格"], ["population", "人口"], ["area", "面积"],
    ["terrain", "地形"], ["climate", "气候"], ["aliases", "别名"], ["motto", "格言"],
    ["rivers", "河流"], ["resources", "资源"]];
  const table = document.createElement("table");
  table.className = "compare-table";
  const thead = document.createElement("tr");
  thead.innerHTML = "<th>维度</th>" + list.map(c => `<th>${c.name}</th>`).join("");
  table.appendChild(thead);
  fields.forEach(([k, label]) => {
    const tr = document.createElement("tr");
    tr.innerHTML = `<th>${label}</th>` + list.map(c => `<td>${fmtField(c[k])}</td>`).join("");
    table.appendChild(tr);
  });
  sec.appendChild(table);
  app.appendChild(sec);
}

function fmtField(v) {
  if (!v) return "—";
  const parsed = tryParseJSON(v);
  if (parsed && Array.isArray(parsed)) return parsed.join("、");
  if (parsed && typeof parsed === "object") return Object.entries(parsed).map(([k, val]) => `${k}:${Array.isArray(val) ? val.join("/") : val}`).join("；");
  return v;
}

// ---- 详情 ----
async function renderDetail() {
  const app = $("app");
  app.innerHTML = `<div class="loader">加载中…</div>`;
  try {
    const r = await req(`/cities/${state.detailId}`);
    state.city = r.data;
    renderDetailContent(r.data);
  } catch (e) {
    app.innerHTML = `<div class="empty">${e.message}</div>`;
  }
}

function renderDetailContent(c) {
  const app = $("app");
  app.innerHTML = "";
  app.appendChild($("tpl-detail").content.cloneNode(true));
  $("d-name").textContent = c.name;
  const sb = $("d-style");
  sb.textContent = styleName[c.style] || c.style;
  sb.className = "badge " + c.style;
  $("d-motto").textContent = "“" + (c.motto || "") + "”";
  $("d-meta").innerHTML = ["founded_year", "population", "area"].map(k => `<span>${fmtField(c[k])}</span>`).join("");
  $("back-btn").onclick = () => { state.view = "list"; render(); };
  $("d-delete").onclick = () => delCity(c.id);
  renderLockbar(c);
  renderModules(c);
  renderCustom(c);
  renderNotes(c);
  bindExport(c.id);
  $("cm-add").onclick = addCustom;
  $("note-add").onclick = addNote;
}

function renderLockbar(c) {
  const bar = $("d-lockbar");
  bar.innerHTML = "";
  const locked = arr(c.locked_fields);
  Object.keys(moduleMeta).forEach(k => {
    const chip = document.createElement("span");
    chip.className = "lock-chip" + (locked.includes(k) ? " on" : "");
    chip.textContent = (locked.includes(k) ? "🔒 " : "🔓 ") + moduleMeta[k][0];
    chip.onclick = () => toggleLock(c.id, k, locked);
    bar.appendChild(chip);
  });
}

async function toggleLock(id, mod, locked) {
  let next;
  if (locked.includes(mod)) next = locked.filter(x => x !== mod);
  else next = [...locked, mod];
  try {
    const r = await req(`/cities/${id}/lock`, { method: "PUT", body: JSON.stringify({ fields: next }) });
    state.city = r.data;
    renderDetailContent(r.data);
    toast(next.includes(mod) ? "已锁定该模块" : "已解锁该模块");
  } catch (e) { toast(e.message, true); }
}

function renderModules(c) {
  const wrap = $("d-modules");
  wrap.innerHTML = "";
  Object.keys(moduleMeta).forEach(key => {
    const [title, fields] = moduleMeta[key];
    const m = document.createElement("div");
    m.className = "module";
    const head = document.createElement("h4");
    head.innerHTML = `<span>${title}</span><span class="mini"><button class="mini-btn" data-regen="${key}">重生成</button><button class="mini-btn" data-edit="${fields}">编辑</button></span>`;
    m.appendChild(head);
    const body = document.createElement("div");
    body.className = "plain";
    body.innerHTML = renderModuleBody(key, c);
    m.appendChild(body);
    wrap.appendChild(m);
  });
  wrap.querySelectorAll("[data-regen]").forEach(b => b.onclick = () => regen(c.id, b.dataset.regen));
  wrap.querySelectorAll("[data-edit]").forEach(b => b.onclick = () => openEdit(c, b.dataset.edit));
}

function renderModuleBody(key, c) {
  switch (key) {
    case "overview":
      return `格言：${c.motto || "—"}\n建立：${fmtField(c.founded_year)}\n人口：${fmtField(c.population)}\n面积：${fmtField(c.area)}\n别名：${arr(c.aliases).join("、") || "—"}`;
    case "history": return renderHistory(arr(c.history));
    case "geography":
      return `地形：${c.terrain || "—"}\n气候：${c.climate || "—"}\n河流：${c.rivers || "—"}\n资源：${arr(c.resources).join("、") || "—"}`;
    case "districts": return renderList2(arr(c.districts), d => `${d.name}：${d.function}`);
    case "landmarks": return renderList2(arr(c.landmarks), l => `${l.city_wide ? "【全城】" : ""}${l.name}（${l.district}）— ${l.description}`);
    case "residents": return renderResidents(obj(c.residents));
    case "economy": return renderEconomy(obj(c.economy));
    case "transport": return renderTransport(obj(c.transport));
    case "social_classes": return renderList2(arr(c.social_classes), s => `${s.name}（${s.proportion}，${s.status})`);
    case "current_conflicts": return renderList2(arr(c.current_conflicts), x => `【${x.category}】${x.desc}（${x.intensity}）`);
    case "atmosphere": return renderAtmosphere(obj(c.atmosphere));
    default: return "";
  }
}

function renderHistory(list) {
  if (!list.length) return "—";
  return list.map(e => `▸ ${e.year}【${e.title}】\n  ${e.description}\n  → ${e.consequence}`).join("\n\n");
}
function renderList2(list, fn) { return list.length ? list.map(fn).map((s, i) => `${i + 1}. ${s}`).join("\n") : "—"; }
function renderResidents(r) { return !r || !r.ethnicity ? "—" : `民族：${arrStr(r.ethnicity)}\n语言：${r.language || "—"}\n宗教：${r.religion || "—"}\n性格：${arrStr(r.personality)}`; }
function renderEconomy(e) { return !e || !e.pillar_industries ? "—" : `支柱产业：${arrStr(e.pillar_industries)}\n特色产品：${arrStr(e.specialty_products)}\n贸易伙伴：${arrStr(e.trade_partners)}`; }
function renderTransport(t) { return !t || !t.external ? "—" : `对外：${arrStr(t.external)}\n城内：${arrStr(t.internal)}`; }
function renderAtmosphere(a) { return !a || !a.color ? "—" : `色调：${a.color}\n气味：${a.smell}\n声音：${a.sound}`; }
function arrStr(v) { return Array.isArray(v) ? v.join("、") : (v || "—"); }

async function regen(id, mod) {
  try {
    const r = await req(`/cities/${id}/regenerate`, { method: "POST", body: JSON.stringify({ module: mod }) });
    state.city = r.data;
    renderDetailContent(r.data);
    toast("已重新生成：" + moduleMeta[mod][0]);
  } catch (e) { toast(e.message, true); }
}

async function delCity(id) {
  if (!confirm("确认删除该城市？此操作不可恢复。")) return;
  try {
    await req(`/cities/${id}`, { method: "DELETE" });
    toast("已删除");
    state.view = "list"; render();
  } catch (e) { toast(e.message, true); }
}

// ---- 编辑弹层 ----
let editCtx = null;
function openEdit(c, fieldsCSV) {
  editCtx = { id: c.id, fields: fieldsCSV.split(",") };
  const m = $("modal");
  m.classList.remove("hidden");
  $("modal-title").textContent = "编辑字段（多个以 JSON 对象形式保存）";
  const obj = {};
  editCtx.fields.forEach(f => { const v = c[f] || (f === "aliases" ? "[]" : tryParseJSON(c[f])); obj[f] = v; });
  $("modal-textarea").value = JSON.stringify(obj, null, 2);
}
$("modal-cancel").onclick = () => $("modal").classList.add("hidden");
$("modal-save").onclick = async () => {
  let parsed;
  try { parsed = JSON.parse($("modal-textarea").value); }
  catch { toast("JSON 格式错误", true); return; }
  const body = {};
  Object.keys(parsed).forEach(k => { body[k] = typeof parsed[k] === "string" ? parsed[k] : JSON.stringify(parsed[k]); });
  try {
    const r = await req(`/cities/${editCtx.id}`, { method: "PUT", body: JSON.stringify(body) });
    state.city = r.data;
    $("modal").classList.add("hidden");
    renderDetailContent(r.data);
    toast("已保存");
  } catch (e) { toast(e.message, true); }
};

// ---- 自定义模块 ----
function renderCustom(c) {
  const wrap = $("d-custom-list");
  wrap.innerHTML = "";
  (c.details || []).forEach(d => {
    const item = document.createElement("div");
    item.className = "cust-item";
    item.innerHTML = `<div class="t">${d.module_name}${d.module_type ? " · " + d.module_type : ""}</div><div class="plain">${d.content}</div>`;
    const del = document.createElement("button");
    del.className = "mini-btn"; del.textContent = "删除"; del.style.cssText = "float:right";
    del.onclick = () => delModule(c.id, d.id);
    item.appendChild(del);
    wrap.appendChild(item);
  });
}
async function addCustom() {
  const name = $("cm-name").value.trim();
  const content = $("cm-content").value.trim();
  if (!name || !content) { toast("模块名与内容不可为空", true); return; }
  try {
    await req(`/cities/${state.city.id}/modules`, { method: "POST", body: JSON.stringify({ name, content }) });
    toast("已添加模块");
    await refreshDetail();
  } catch (e) { toast(e.message, true); }
}
async function delModule(cid, mid) {
  try {
    await req(`/cities/${cid}/modules/${mid}`, { method: "DELETE" });
    toast("已删除模块");
    await refreshDetail();
  } catch (e) { toast(e.message, true); }
}

// ---- 备注 ----
function renderNotes(c) {
  const wrap = $("d-notes");
  wrap.innerHTML = "";
  arr(c.custom_notes).forEach(n => {
    const item = document.createElement("div");
    item.className = "note-item";
    item.innerHTML = `<div class="t">${n.title}</div><div class="b">${n.body}</div>`;
    wrap.appendChild(item);
  });
}
async function addNote() {
  const title = $("note-title").value.trim();
  const body = $("note-body").value.trim();
  if (!title || !body) { toast("标题与正文不可为空", true); return; }
  try {
    await req(`/cities/${state.city.id}/notes`, { method: "POST", body: JSON.stringify({ title, body }) });
    toast("已追加备注");
    await refreshDetail();
  } catch (e) { toast(e.message, true); }
}

async function refreshDetail() {
  const r = await req(`/cities/${state.detailId}`);
  state.city = r.data;
  renderDetailContent(r.data);
}

// ---- 导出 ----
function bindExport(id) {
  document.querySelectorAll("[data-export]").forEach(b => {
    b.onclick = () => doExport(id, b.dataset.export);
  });
}
async function doExport(id, kind) {
  try {
    if (kind === "copy") {
      const r = await req(`/cities/${id}/export/copy`);
      const d = typeof r === "string" ? r : r.data.text;
      navigator.clipboard.writeText(d);
      toast("已复制到剪贴板");
      return;
    }
    if (kind === "thumbnail") {
      const text = await req(`/cities/${id}/export/thumbnail`);
      openText(text, "城市缩略图");
      return;
    }
    if (kind === "pdf") {
      const html = await req(`/cities/${id}/export/pdf`);
      const w = window.open("", "_blank");
      w.document.write(html);
      w.document.close();
      return;
    }
    const url = apiBase + `/cities/${id}/export/${kind}`;
    const r = await fetch(url, { headers: { Authorization: "Bearer " + getToken() } });
    const blob = await r.blob();
    const a = document.createElement("a");
    a.href = URL.createObjectURL(blob);
    a.download = kind === "markdown" ? "city.md" : "city.json";
    a.click();
    toast("已下载");
  } catch (e) { toast(e.message, true); }
}
function openText(text, title) {
  const m = $("modal");
  m.classList.remove("hidden");
  $("modal-title").textContent = title;
  $("modal-textarea").value = text;
}

// ---- 启动 ----
$("brand").onclick = () => { if (getToken()) { state.view = "generate"; render(); } };
render();
