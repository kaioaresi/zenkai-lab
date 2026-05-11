const STORAGE_KEY = "system-design-training-progress-v1";
const USER_PROFILES_STORAGE_KEY = "system-design-training-user-profiles-v1";
const ACTIVE_USER_STORAGE_KEY = "system-design-training-active-user-v1";
const PROGRESS_COOKIE_KEY = "system-design-training-progress-snapshot-v1";
const COOKIE_MAX_AGE_SECONDS = 60 * 60 * 24 * 365;
const CONTENT_VERSION = "20260511-mermaid";

const state = {
  modules: [],
  currentModuleId: null,
  profile: createEmptyProfile(),
};

const elements = {
  profileForm: document.querySelector("#profile-form"),
  studentName: document.querySelector("#student-name"),
  studentSummary: document.querySelector("#student-summary"),
  progressLabel: document.querySelector("#progress-label"),
  progressFill: document.querySelector("#progress-fill"),
  progressMeta: document.querySelector("#progress-meta"),
  moduleCounter: document.querySelector("#module-counter"),
  moduleList: document.querySelector("#module-list"),
  currentModuleTitle: document.querySelector("#current-module-title"),
  currentModuleSummary: document.querySelector("#current-module-summary"),
  moduleStatus: document.querySelector("#module-status"),
  markComplete: document.querySelector("#mark-complete"),
  moduleNotes: document.querySelector("#module-notes"),
  questionList: document.querySelector("#question-list"),
  moduleContent: document.querySelector("#module-content"),
  prevModule: document.querySelector("#prev-module"),
  nextModule: document.querySelector("#next-module"),
  saveJson: document.querySelector("#save-json"),
  importJson: document.querySelector("#import-json"),
  progressRecovery: document.querySelector("#progress-recovery"),
};

init().catch((error) => {
  console.error(error);
  elements.moduleContent.innerHTML = getStartupErrorMessage();
});

async function init() {
  if (window.location.protocol === "file:") {
    throw new Error("O site precisa ser servido por HTTP para carregar os arquivos do treinamento.");
  }

  state.modules = await loadModules();
  hydratePersistedState();
  ensureModuleData();
  bindEvents();
  renderSidebar();
  renderProgress();
  selectInitialModule();
}

function createEmptyProfile() {
  return {
    usuario: {
      nome: "",
      ultimaVisita: "",
      faseAtual: "",
      progressoPercentual: 0,
    },
    modulos: {},
  };
}

async function loadModules() {
  const response = await fetch(withCacheBust("./data/modules.json"), { cache: "no-store" });
  if (!response.ok) {
    throw new Error("Falha ao carregar modules.json");
  }
  return response.json();
}

function withCacheBust(path) {
  const separator = path.includes("?") ? "&" : "?";
  return `${path}${separator}v=${CONTENT_VERSION}`;
}

function getStartupErrorMessage() {
  if (window.location.protocol === "file:") {
    return `
      <p>O site precisa ser aberto por um servidor HTTP local para carregar os módulos.</p>
      <p>Execute <code>make site</code> na raiz do treinamento e acesse <code>http://localhost:8765/site/</code>.</p>
    `;
  }

  return "<p>Não foi possível carregar o treinamento. Verifique se o servidor foi iniciado na raiz do treinamento.</p>";
}

function hydratePersistedState() {
  const storedProfile = readStoredProfile();
  const cookieSnapshot = readProgressSnapshotCookie();

  if (!storedProfile) {
    if (cookieSnapshot) {
      state.profile = mergeProfile(createEmptyProfile(), cookieSnapshot);
      showProgressRecoveryMessage("Recuperei fase atual e status dos módulos a partir do cookie deste navegador.");
    } else {
      showProgressRecoveryMessage(
        "Nenhum progresso foi encontrado nesta origem. Se você acessou antes por outro host, porta ou domínio, importe o JSON exportado anteriormente."
      );
    }
    return;
  }

  state.profile = mergeProfile(createEmptyProfile(), storedProfile);
  if (cookieSnapshot && profileProgressScore(cookieSnapshot) > profileProgressScore(storedProfile)) {
    state.profile = mergeProgressSnapshot(state.profile, cookieSnapshot);
    showProgressRecoveryMessage("Recuperei status mais recente dos módulos a partir do cookie deste navegador.");
  }
}

function readStoredProfile() {
  try {
    const activeUserKey = localStorage.getItem(ACTIVE_USER_STORAGE_KEY);
    const profiles = readUserProfiles();
    if (activeUserKey && profiles[activeUserKey]) {
      return profiles[activeUserKey];
    }

    const mostRecentProfile = getMostRecentUserProfile(profiles);
    if (mostRecentProfile) {
      return mostRecentProfile;
    }

    const rawLegacyProfile = localStorage.getItem(STORAGE_KEY);
    if (!rawLegacyProfile) {
      return null;
    }

    const legacyProfile = JSON.parse(rawLegacyProfile);
    if (legacyProfile && typeof legacyProfile === "object") {
      migrateLegacyProfile(legacyProfile);
      return legacyProfile;
    }

    return null;
  } catch (error) {
    console.warn("Nao foi possivel ler progresso completo do localStorage.", error);
    return null;
  }
}

function readStoredProfileByName(name) {
  const userKey = getUserKey(name);
  if (!userKey) {
    return null;
  }

  try {
    return readUserProfiles()[userKey] || null;
  } catch (error) {
    console.warn("Nao foi possivel ler progresso do usuario.", error);
    return null;
  }
}

function readUserProfiles() {
  const rawProfiles = localStorage.getItem(USER_PROFILES_STORAGE_KEY);
  if (!rawProfiles) {
    return {};
  }

  const parsed = JSON.parse(rawProfiles);
  return parsed && typeof parsed === "object" ? parsed : {};
}

function getMostRecentUserProfile(profiles) {
  return Object.values(profiles)
    .filter((profile) => profile && typeof profile === "object")
    .sort((first, second) => {
      const firstVisit = new Date(first.usuario?.ultimaVisita || 0).getTime();
      const secondVisit = new Date(second.usuario?.ultimaVisita || 0).getTime();
      return secondVisit - firstVisit;
    })[0] || null;
}

function migrateLegacyProfile(profile) {
  if (!profile?.usuario?.nome) {
    return;
  }

  const userKey = getUserKey(profile.usuario.nome);
  const profiles = readUserProfiles();
  if (!profiles[userKey] || profileProgressScore(profile) > profileProgressScore(profiles[userKey])) {
    profiles[userKey] = profile;
    localStorage.setItem(USER_PROFILES_STORAGE_KEY, JSON.stringify(profiles));
    localStorage.setItem(ACTIVE_USER_STORAGE_KEY, userKey);
  }
}

function mergeProfile(base, incoming) {
  const mergedModules = {
    ...base.modulos,
  };

  Object.entries(incoming.modulos || {}).forEach(([moduleId, moduleData]) => {
    mergedModules[moduleId] = {
      ...(mergedModules[moduleId] || {}),
      ...moduleData,
      questionamentos: {
        ...(mergedModules[moduleId]?.questionamentos || {}),
        ...(moduleData.questionamentos || {}),
      },
    };
  });

  return {
    usuario: {
      ...base.usuario,
      ...(incoming.usuario || {}),
    },
    modulos: mergedModules,
  };
}

function mergeProgressSnapshot(profile, snapshot) {
  const merged = mergeProfile(createEmptyProfile(), profile);

  merged.usuario = {
    ...merged.usuario,
    ...(snapshot.usuario || {}),
  };

  Object.entries(snapshot.modulos || {}).forEach(([moduleId, moduleData]) => {
    const currentModule = merged.modulos[moduleId] || {
      status: "nao_iniciado",
      nota: "",
      questionamentos: {},
    };

    merged.modulos[moduleId] = {
      ...currentModule,
      status: moduleData.status || currentModule.status,
    };
  });

  return merged;
}

function profileProgressScore(profile) {
  let score = 0;

  if (profile?.usuario?.nome) {
    score += 1;
  }
  if (profile?.usuario?.faseAtual) {
    score += 1;
  }

  Object.values(profile?.modulos || {}).forEach((moduleData) => {
    if (moduleData.status === "concluido") {
      score += 5;
    } else if (moduleData.status === "em_andamento") {
      score += 3;
    }
    if (moduleData.nota?.trim()) {
      score += 4;
    }
    if (Object.values(moduleData.questionamentos || {}).some((value) => value?.trim())) {
      score += 4;
    }
  });

  return score;
}

function showProgressRecoveryMessage(message) {
  if (!elements.progressRecovery) {
    return;
  }
  elements.progressRecovery.textContent = message;
  elements.progressRecovery.classList.remove("hidden");
}

function hideProgressRecoveryMessage() {
  if (!elements.progressRecovery) {
    return;
  }
  elements.progressRecovery.textContent = "";
  elements.progressRecovery.classList.add("hidden");
}

function getUserKey(name) {
  return name
    .trim()
    .toLocaleLowerCase("pt-BR")
    .normalize("NFD")
    .replace(/[\u0300-\u036f]/g, "")
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-+|-+$/g, "");
}

function ensureModuleData() {
  state.modules.forEach((module) => {
    if (!state.profile.modulos[module.id]) {
      state.profile.modulos[module.id] = {
        status: "nao_iniciado",
        nota: "",
        questionamentos: {},
      };
    }

    module.questions.forEach((_, index) => {
      const key = `q${index + 1}`;
      if (!Object.prototype.hasOwnProperty.call(state.profile.modulos[module.id].questionamentos, key)) {
        state.profile.modulos[module.id].questionamentos[key] = "";
      }
    });
  });

  if (state.profile.usuario.nome) {
    elements.studentName.value = state.profile.usuario.nome;
  }
}

function bindEvents() {
  elements.profileForm.addEventListener("submit", (event) => {
    event.preventDefault();
    const name = elements.studentName.value.trim();
    if (!name) {
      return;
    }

    const storedProfile = readStoredProfileByName(name);
    const currentModuleId = state.currentModuleId;
    if (storedProfile && profileProgressScore(storedProfile) >= profileProgressScore(state.profile)) {
      state.profile = mergeProfile(createEmptyProfile(), storedProfile);
      showProgressRecoveryMessage(`Carreguei o progresso salvo para ${name}.`);
    } else {
      state.profile.usuario.nome = name;
      hideProgressRecoveryMessage();
    }

    state.profile.usuario.nome = name;
    ensureModuleData();
    touchProfile();
    persistState();
    renderSidebar();
    renderProgress();
    renderStudentSummary();
    openModule(state.profile.usuario.faseAtual || currentModuleId || state.modules[0]?.id);
  });

  elements.moduleStatus.addEventListener("change", () => {
    const moduleData = getCurrentModuleData();
    if (!moduleData) {
      return;
    }
    moduleData.status = elements.moduleStatus.value;
    touchProfile();
    persistState();
    renderSidebar();
    renderProgress();
  });

  elements.markComplete.addEventListener("click", () => {
    const moduleData = getCurrentModuleData();
    if (!moduleData) {
      return;
    }
    moduleData.status = "concluido";
    elements.moduleStatus.value = "concluido";
    touchProfile();
    persistState();
    renderSidebar();
    renderProgress();
  });

  elements.moduleNotes.addEventListener("input", () => {
    const moduleData = getCurrentModuleData();
    if (!moduleData) {
      return;
    }
    moduleData.nota = elements.moduleNotes.value;
    autoPromoteStatus(moduleData);
    touchProfile();
    persistState();
    renderSidebar();
    renderProgress();
  });

  elements.prevModule.addEventListener("click", () => {
    navigateModule(-1);
  });

  elements.nextModule.addEventListener("click", () => {
    navigateModule(1);
  });

  elements.saveJson.addEventListener("click", exportJson);
  elements.importJson.addEventListener("change", importJson);
}

function selectInitialModule() {
  const hashModuleId = window.location.hash.replace(/^#/, "");
  const validHashModule = state.modules.find((module) => module.id === hashModuleId);
  const validSavedModule = state.modules.find((module) => module.id === state.profile.usuario.faseAtual);
  const firstModule = validHashModule || validSavedModule || state.modules[0];
  if (!firstModule) {
    return;
  }
  openModule(firstModule.id);
  renderStudentSummary();
}

function renderSidebar() {
  elements.moduleCounter.textContent = `${state.modules.length} módulos`;
  elements.moduleList.innerHTML = "";

  state.modules.forEach((module) => {
    const moduleData = state.profile.modulos[module.id];
    const item = document.createElement("li");
    const button = document.createElement("button");
    button.type = "button";
    button.className = "module-button";
    if (module.id === state.currentModuleId) {
      button.classList.add("active");
    }

    button.innerHTML = `
      <strong>${escapeHtml(module.title)}</strong>
      <span>${escapeHtml(module.summary)}</span>
      <small class="status-pill" data-status="${moduleData.status}">${humanizeStatus(moduleData.status)}</small>
    `;

    button.addEventListener("click", () => openModule(module.id));
    item.appendChild(button);
    elements.moduleList.appendChild(item);
  });
}

function renderStudentSummary() {
  if (!state.profile.usuario.nome) {
    elements.studentSummary.classList.add("hidden");
    elements.studentSummary.innerHTML = "";
    return;
  }

  elements.studentSummary.classList.remove("hidden");
  elements.studentSummary.innerHTML = `
    <strong>${escapeHtml(state.profile.usuario.nome)}</strong>
    <p class="muted">Última visita: ${formatDate(state.profile.usuario.ultimaVisita) || "agora"}</p>
  `;
}

function renderProgress() {
  const completed = state.modules.filter((module) => state.profile.modulos[module.id]?.status === "concluido").length;
  const percentage = state.modules.length ? Math.round((completed / state.modules.length) * 100) : 0;

  state.profile.usuario.progressoPercentual = percentage;
  elements.progressLabel.textContent = `${percentage}%`;
  elements.progressFill.style.width = `${percentage}%`;
  elements.progressMeta.textContent =
    completed > 0
      ? `${completed} de ${state.modules.length} módulos concluídos.`
      : "Nenhum módulo concluído ainda.";
}

async function openModule(moduleId) {
  const module = state.modules.find((item) => item.id === moduleId);
  if (!module) {
    return;
  }

  state.currentModuleId = module.id;
  state.profile.usuario.faseAtual = module.id;
  updateModuleHash(module.id);
  touchProfile();
  persistState();

  elements.currentModuleTitle.textContent = module.title;
  elements.currentModuleSummary.textContent = module.summary;

  renderSidebar();
  renderModuleForm(module);
  renderNavigationState();
  await renderModuleContent(module);
}

function renderModuleForm(module) {
  const moduleData = state.profile.modulos[module.id];
  elements.moduleStatus.value = moduleData.status;
  elements.moduleNotes.value = moduleData.nota || "";
  elements.questionList.innerHTML = "";

  module.questions.forEach((question, index) => {
    const key = `q${index + 1}`;
    const card = document.createElement("div");
    card.className = "question-card";
    card.innerHTML = `
      <p>${escapeHtml(question)}</p>
      <textarea rows="4" data-question-key="${key}" placeholder="Escreva sua resposta.">${escapeHtml(
        moduleData.questionamentos[key] || ""
      )}</textarea>
    `;

    const textarea = card.querySelector("textarea");
    textarea.addEventListener("input", () => {
      moduleData.questionamentos[key] = textarea.value;
      autoPromoteStatus(moduleData);
      touchProfile();
      persistState();
      renderSidebar();
      renderProgress();
    });

    elements.questionList.appendChild(card);
  });
}

function renderNavigationState() {
  const currentIndex = state.modules.findIndex((module) => module.id === state.currentModuleId);
  elements.prevModule.disabled = currentIndex <= 0;
  elements.nextModule.disabled = currentIndex === -1 || currentIndex >= state.modules.length - 1;
}

async function renderModuleContent(module) {
  elements.moduleContent.innerHTML = "<p>Carregando conteúdo...</p>";

  try {
    const response = await fetch(withCacheBust(module.contentPath), { cache: "no-store" });
    if (!response.ok) {
      throw new Error(`Falha ao carregar ${module.contentPath}`);
    }

    const markdown = await response.text();
    elements.moduleContent.innerHTML = renderMarkdown(markdown, module.contentPath);
    renderMermaidDiagrams();
  } catch (error) {
    console.error(error);
    elements.moduleContent.innerHTML = "<p>Não foi possível carregar o conteúdo deste módulo.</p>";
  }
}

function navigateModule(direction) {
  const currentIndex = state.modules.findIndex((module) => module.id === state.currentModuleId);
  const nextIndex = currentIndex + direction;
  if (nextIndex < 0 || nextIndex >= state.modules.length) {
    return;
  }
  openModule(state.modules[nextIndex].id);
}

function getCurrentModuleData() {
  if (!state.currentModuleId) {
    return null;
  }
  return state.profile.modulos[state.currentModuleId];
}

function touchProfile() {
  state.profile.usuario.ultimaVisita = new Date().toISOString();
}

function persistState() {
  try {
    const userKey = getUserKey(state.profile.usuario.nome || "");
    localStorage.setItem(STORAGE_KEY, JSON.stringify(state.profile, null, 2));
    if (userKey) {
      const profiles = readUserProfiles();
      profiles[userKey] = mergeProfile(createEmptyProfile(), state.profile);
      localStorage.setItem(USER_PROFILES_STORAGE_KEY, JSON.stringify(profiles));
      localStorage.setItem(ACTIVE_USER_STORAGE_KEY, userKey);
    }
  } catch (error) {
    console.warn("Nao foi possivel salvar progresso completo no localStorage.", error);
  }
  writeProgressSnapshotCookie();
}

function exportJson() {
  if (!state.profile.usuario.nome.trim()) {
    alert("Informe o nome do aluno antes de exportar o progresso.");
    return;
  }

  touchProfile();
  persistState();

  const blob = new Blob([JSON.stringify(state.profile, null, 2)], { type: "application/json" });
  const url = URL.createObjectURL(blob);
  const anchor = document.createElement("a");
  const safeName = state.profile.usuario.nome.toLowerCase().replace(/[^a-z0-9]+/g, "-");

  anchor.href = url;
  anchor.download = `progresso-${safeName || "aluno"}.json`;
  anchor.click();
  URL.revokeObjectURL(url);
}

async function importJson(event) {
  const [file] = event.target.files || [];
  if (!file) {
    return;
  }

  try {
    const text = await file.text();
    const parsed = JSON.parse(text);
    state.profile = mergeProfile(createEmptyProfile(), parsed);
    ensureModuleData();
    persistState();
    elements.studentName.value = state.profile.usuario.nome || "";
    renderStudentSummary();
    renderSidebar();
    renderProgress();
    selectInitialModule();
  } catch (error) {
    console.error(error);
    alert("Arquivo JSON inválido.");
  } finally {
    event.target.value = "";
  }
}

function autoPromoteStatus(moduleData) {
  const hasNotes = moduleData.nota.trim().length > 0;
  const hasAnswers = Object.values(moduleData.questionamentos).some((value) => value.trim().length > 0);
  if (moduleData.status === "nao_iniciado" && (hasNotes || hasAnswers)) {
    moduleData.status = "em_andamento";
    elements.moduleStatus.value = "em_andamento";
  }
}

function updateModuleHash(moduleId) {
  const nextHash = `#${moduleId}`;
  if (window.location.hash === nextHash) {
    return;
  }
  history.replaceState(null, "", nextHash);
}

function createProgressSnapshot() {
  const modulos = {};
  Object.entries(state.profile.modulos).forEach(([moduleId, moduleData]) => {
    modulos[moduleId] = {
      status: moduleData.status,
    };
  });

  return {
    usuario: {
      nome: state.profile.usuario.nome,
      ultimaVisita: state.profile.usuario.ultimaVisita,
      faseAtual: state.profile.usuario.faseAtual,
      progressoPercentual: state.profile.usuario.progressoPercentual,
    },
    modulos,
  };
}

function writeProgressSnapshotCookie() {
  try {
    const encoded = encodeURIComponent(JSON.stringify(createProgressSnapshot()));
    document.cookie = `${PROGRESS_COOKIE_KEY}=${encoded}; path=/; max-age=${COOKIE_MAX_AGE_SECONDS}; SameSite=Lax`;
  } catch (error) {
    console.warn("Nao foi possivel salvar snapshot de progresso em cookie.", error);
  }
}

function readProgressSnapshotCookie() {
  const prefix = `${PROGRESS_COOKIE_KEY}=`;
  const cookie = document.cookie
    .split(";")
    .map((item) => item.trim())
    .find((item) => item.startsWith(prefix));

  if (!cookie) {
    return null;
  }

  try {
    return JSON.parse(decodeURIComponent(cookie.slice(prefix.length)));
  } catch (error) {
    console.warn("Snapshot de progresso em cookie invalido, ignorando.", error);
    return null;
  }
}

function humanizeStatus(status) {
  switch (status) {
    case "concluido":
      return "Concluído";
    case "em_andamento":
      return "Em andamento";
    default:
      return "Não iniciado";
  }
}

function formatDate(value) {
  if (!value) {
    return "";
  }
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) {
    return "";
  }
  return new Intl.DateTimeFormat("pt-BR", {
    dateStyle: "short",
    timeStyle: "short",
  }).format(date);
}

function escapeHtml(value) {
  return String(value)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#39;");
}

function renderMarkdown(markdown, contentPath) {
  const lines = markdown.replace(/\r/g, "").split("\n");
  const html = [];
  let inCodeBlock = false;
  let codeLanguage = "";
  let codeBuffer = [];
  let listType = null;
  let paragraphBuffer = [];
  let blockquoteBuffer = [];
  let tableBuffer = [];

  const flushParagraph = () => {
    if (paragraphBuffer.length === 0) {
      return;
    }
    html.push(`<p>${renderInline(paragraphBuffer.join(" "))}</p>`);
    paragraphBuffer = [];
  };

  const flushList = () => {
    if (!listType) {
      return;
    }
    html.push(`</${listType}>`);
    listType = null;
  };

  const flushBlockquote = () => {
    if (blockquoteBuffer.length === 0) {
      return;
    }
    html.push(`<blockquote><p>${renderInline(blockquoteBuffer.join(" "))}</p></blockquote>`);
    blockquoteBuffer = [];
  };

  const flushTable = () => {
    if (tableBuffer.length < 2) {
      tableBuffer = [];
      return;
    }

    const rows = tableBuffer
      .filter((row, index) => !(index === 1 && /^(\|\s*:?-+:?\s*)+\|?$/.test(row.trim())))
      .map((row) => splitTableRow(row));

    if (rows.length < 2) {
      tableBuffer = [];
      return;
    }

    const [header, ...body] = rows;
    html.push("<table><thead><tr>");
    header.forEach((cell) => {
      html.push(`<th>${renderInline(cell)}</th>`);
    });
    html.push("</tr></thead><tbody>");
    body.forEach((row) => {
      html.push("<tr>");
      row.forEach((cell) => {
        html.push(`<td>${renderInline(cell)}</td>`);
      });
      html.push("</tr>");
    });
    html.push("</tbody></table>");
    tableBuffer = [];
  };

  const flushAll = () => {
    flushParagraph();
    flushList();
    flushBlockquote();
    flushTable();
  };

  lines.forEach((line) => {
    if (line.trim().startsWith("```")) {
      flushAll();
      if (inCodeBlock) {
        html.push(renderCodeBlock(codeLanguage, codeBuffer.join("\n")));
        codeBuffer = [];
        codeLanguage = "";
        inCodeBlock = false;
      } else {
        codeLanguage = line.trim().replace(/^```/, "").trim().toLowerCase();
        inCodeBlock = true;
      }
      return;
    }

    if (inCodeBlock) {
      codeBuffer.push(line);
      return;
    }

    if (isTableLine(line)) {
      flushParagraph();
      flushList();
      flushBlockquote();
      tableBuffer.push(line);
      return;
    }

    if (tableBuffer.length > 0) {
      flushTable();
    }

    const trimmed = line.trim();
    if (!trimmed) {
      flushParagraph();
      flushList();
      flushBlockquote();
      return;
    }

    if (trimmed === "---") {
      flushAll();
      html.push("<hr>");
      return;
    }

    if (trimmed.startsWith(">")) {
      flushParagraph();
      flushList();
      blockquoteBuffer.push(trimmed.replace(/^>\s?/, ""));
      return;
    }

    const headingMatch = trimmed.match(/^(#{1,4})\s+(.*)$/);
    if (headingMatch) {
      flushAll();
      const level = headingMatch[1].length;
      html.push(`<h${level}>${renderInline(headingMatch[2])}</h${level}>`);
      return;
    }

    const orderedMatch = trimmed.match(/^\d+\.\s+(.*)$/);
    if (orderedMatch) {
      flushParagraph();
      flushBlockquote();
      if (listType !== "ol") {
        flushList();
        listType = "ol";
        html.push("<ol>");
      }
      html.push(`<li>${renderInline(orderedMatch[1])}</li>`);
      return;
    }

    const unorderedMatch = trimmed.match(/^[-*]\s+(.*)$/);
    if (unorderedMatch) {
      flushParagraph();
      flushBlockquote();
      if (listType !== "ul") {
        flushList();
        listType = "ul";
        html.push("<ul>");
      }
      html.push(`<li>${renderInline(unorderedMatch[1])}</li>`);
      return;
    }

    paragraphBuffer.push(trimmed);
  });

  if (inCodeBlock) {
    html.push(renderCodeBlock(codeLanguage, codeBuffer.join("\n")));
  }

  flushAll();
  return rewriteRelativeLinks(html.join(""), contentPath);
}

function renderCodeBlock(language, code) {
  if (language === "mermaid") {
    return `<div class="mermaid">${escapeHtml(code)}</div>`;
  }

  const languageClass = language ? ` class="language-${escapeAttribute(language)}"` : "";
  return `<pre><code${languageClass}>${escapeHtml(code)}</code></pre>`;
}

async function renderMermaidDiagrams() {
  const diagrams = [...elements.moduleContent.querySelectorAll(".mermaid")];
  if (diagrams.length === 0) {
    return;
  }

  if (!window.mermaid) {
    diagrams.forEach((diagram) => renderMermaidFallback(diagram));
    return;
  }

  try {
    window.mermaid.initialize({
      startOnLoad: false,
      securityLevel: "strict",
      theme: "base",
      themeVariables: {
        primaryColor: "#f4ead8",
        primaryTextColor: "#201a14",
        primaryBorderColor: "#b88746",
        lineColor: "#5f6f52",
        secondaryColor: "#e8f0ea",
        tertiaryColor: "#ffffff",
        fontFamily: "Inter, system-ui, sans-serif",
      },
    });
    await window.mermaid.run({
      nodes: diagrams,
    });
  } catch (error) {
    console.warn("Nao foi possivel renderizar Mermaid.", error);
    diagrams.forEach((diagram) => renderMermaidFallback(diagram));
  }
}

function renderMermaidFallback(diagram) {
  const code = diagram.textContent || "";
  const pre = document.createElement("pre");
  const codeElement = document.createElement("code");
  codeElement.className = "language-mermaid";
  codeElement.textContent = code;
  pre.appendChild(codeElement);
  diagram.replaceWith(pre);
}

function renderInline(text) {
  let result = escapeHtml(text);
  result = result.replace(/!\[([^\]]*)\]\(([^)]+)\)/g, (_, alt, src) => {
    const label = alt ? `Diagrama: ${alt}` : "Diagrama";
    return `<a href="${escapeAttribute(src)}" target="_blank" rel="noreferrer">${escapeHtml(label)}</a>`;
  });
  result = result.replace(/\[([^\]]+)\]\(([^)]+)\)/g, (_, label, href) => {
    return `<a href="${escapeAttribute(href)}" target="_blank" rel="noreferrer">${label}</a>`;
  });
  result = result.replace(/\*\*([^*]+)\*\*/g, "<strong>$1</strong>");
  result = result.replace(/\*([^*]+)\*/g, "<em>$1</em>");
  result = result.replace(/`([^`]+)`/g, "<code>$1</code>");
  return result;
}

function escapeAttribute(value) {
  return String(value).replaceAll('"', "&quot;");
}

function isTableLine(line) {
  return line.includes("|") && line.trim().startsWith("|");
}

function splitTableRow(row) {
  return row
    .trim()
    .replace(/^\|/, "")
    .replace(/\|$/, "")
    .split("|")
    .map((cell) => cell.trim());
}

function rewriteRelativeLinks(html, contentPath) {
  const contentUrl = new URL(contentPath, window.location.href);
  return html.replace(/(src|href)="([^":]+)"/g, (_, attr, target) => {
    if (
      target.startsWith("http") ||
      target.startsWith("#") ||
      target.startsWith("mailto:") ||
      target.startsWith("tel:") ||
      target.startsWith("./data")
    ) {
      return `${attr}="${target}"`;
    }

    const resolved = new URL(target, contentUrl);
    return `${attr}="${resolved.href}"`;
  });
}
