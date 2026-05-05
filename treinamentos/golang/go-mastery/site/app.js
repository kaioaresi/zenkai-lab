const STORAGE_KEY = "go-mastery-progress-v1";
const DEFAULT_CHECKPOINTS = [
  { key: "read", label: "Li a fase com atencao" },
  { key: "labs", label: "Executei os labs guiados" },
  { key: "exercises", label: "Conclui os exercicios principais" },
  { key: "tests", label: "Rodei go fmt, go vet e testes aplicaveis" },
  { key: "summary", label: "Registrei minha explicacao final" }
];
let mermaidLoader = null;

const state = {
  contentIndex: null,
  questionsIndex: null,
  moduleOrder: [],
  moduleMap: new Map(),
  phaseMap: new Map(),
  progress: loadProgress(),
  activePhaseId: null,
  activeModuleId: null
};

const elements = {
  phaseNav: document.getElementById("phase-nav"),
  phaseCards: document.getElementById("phase-cards"),
  dashboardView: document.getElementById("dashboard-view"),
  moduleView: document.getElementById("module-view"),
  pageTitle: document.getElementById("page-title"),
  pageSubtitle: document.getElementById("page-subtitle"),
  phaseKicker: document.getElementById("phase-kicker"),
  statusPill: document.getElementById("status-pill"),
  moduleContent: document.getElementById("module-content"),
  moduleQuestions: document.getElementById("module-questions"),
  moduleMeta: document.getElementById("module-meta"),
  questionsList: document.getElementById("questions-list"),
  checkpointList: document.getElementById("checkpoint-list"),
  moduleNotes: document.getElementById("module-notes"),
  completeButton: document.getElementById("complete-button"),
  nextButton: document.getElementById("next-button"),
  saveNotesButton: document.getElementById("save-notes-button"),
  resumeButton: document.getElementById("resume-button"),
  exportButton: document.getElementById("export-button"),
  importInput: document.getElementById("import-input"),
  studentName: document.getElementById("student-name"),
  studentProgressOwner: document.getElementById("student-progress-owner"),
  overallProgressBar: document.getElementById("overall-progress-bar"),
  overallProgressLabel: document.getElementById("overall-progress-label"),
  overallProgressText: document.getElementById("overall-progress-text")
};

boot().catch((error) => {
  elements.pageTitle.textContent = "Falha ao carregar o treinamento";
  elements.pageSubtitle.textContent = error.message;
});

async function boot() {
  const [contentResponse, questionsResponse] = await Promise.all([
    fetch("./content-index.json"),
    fetch("./questions.json")
  ]);

  if (!contentResponse.ok) {
    throw new Error("Nao foi possivel carregar o indice de conteudo.");
  }

  state.contentIndex = await contentResponse.json();
  state.questionsIndex = questionsResponse.ok ? await questionsResponse.json() : { modules: {} };
  hydrateMaps();
  bindEvents();
  renderNavigation();
  renderDashboard();
  syncRoute();
  window.addEventListener("hashchange", syncRoute);
}

function hydrateMaps() {
  for (const phase of state.contentIndex.phases) {
    state.phaseMap.set(phase.id, phase);
    for (const module of phase.modules) {
      state.moduleOrder.push(module.id);
      state.moduleMap.set(module.id, { ...module, phaseId: phase.id, phaseTitle: phase.title });
    }
  }
}

function bindEvents() {
  elements.completeButton.addEventListener("click", () => {
    if (!state.activeModuleId) return;
    const isDone = isCompleted(state.activeModuleId);
    if (isDone) {
      state.progress.completedModules = state.progress.completedModules.filter(
        (moduleId) => moduleId !== state.activeModuleId
      );
    } else {
      state.progress.completedModules = uniqueList([
        ...state.progress.completedModules,
        state.activeModuleId
      ]);
    }

    state.progress.currentModule = state.activeModuleId;
    touchProgress();
    persistProgress();
    refreshUI();
  });

  elements.nextButton.addEventListener("click", () => {
    const nextModule = getNextModuleId(state.activeModuleId);
    if (nextModule) {
      location.hash = `#/module/${encodeURIComponent(nextModule)}`;
    }
  });

  elements.saveNotesButton.addEventListener("click", () => {
    if (!state.activeModuleId) return;
    state.progress.notes[state.activeModuleId] = elements.moduleNotes.value.trim();
    state.progress.currentModule = state.activeModuleId;
    touchProgress();
    persistProgress();
    refreshUI();
  });

  elements.moduleNotes.addEventListener("blur", () => {
    if (!state.activeModuleId) return;
    state.progress.notes[state.activeModuleId] = elements.moduleNotes.value.trim();
    touchProgress();
    persistProgress();
  });

  elements.resumeButton.addEventListener("click", () => {
    const target = state.progress.currentModule || state.moduleOrder[0];
    if (target) {
      location.hash = `#/module/${encodeURIComponent(target)}`;
    }
  });

  elements.exportButton.addEventListener("click", exportProgress);
  elements.importInput.addEventListener("change", importProgress);
  elements.studentName.addEventListener("input", () => {
    state.progress.studentName = elements.studentName.value.trim();
    touchProgress();
    persistProgress();
    refreshUI();
  });
}

function syncRoute() {
  const hash = window.location.hash || "#/";
  const moduleMatch = hash.match(/^#\/module\/(.+)$/);
  const phaseMatch = hash.match(/^#\/phase\/(.+)$/);

  if (moduleMatch) {
    const moduleId = decodeURIComponent(moduleMatch[1]);
    if (state.moduleMap.has(moduleId)) {
      renderModule(moduleId);
      return;
    }
  }

  if (phaseMatch) {
    const phaseId = decodeURIComponent(phaseMatch[1]);
    if (state.phaseMap.has(phaseId)) {
      renderPhaseOverview(phaseId);
      return;
    }
  }

  renderDashboard();
}

function renderNavigation() {
  const phaseMarkup = state.contentIndex.phases
    .map((phase) => {
      const progress = getPhaseProgress(phase);
      const modulesMarkup = phase.modules
        .map(
          (module) => `
            <li>
              <span class="module-bullet ${isCompleted(module.id) ? "done" : ""}"></span>
              <a href="#/module/${encodeURIComponent(module.id)}">${escapeHtml(module.title)}</a>
            </li>
          `
        )
        .join("");

      return `
        <section class="phase-link ${phase.id === state.activePhaseId ? "active" : ""}">
          <div class="phase-link-head">
            <a href="#/phase/${encodeURIComponent(phase.id)}">${escapeHtml(phase.shortTitle)}</a>
            <strong>${progress.completed}/${progress.total}</strong>
          </div>
          <div class="phase-progress">
            <div class="progress-track">
              <div class="progress-fill" style="width:${progress.percent}%"></div>
            </div>
          </div>
          <ul>${modulesMarkup}</ul>
        </section>
      `;
    })
    .join("");

  elements.phaseNav.innerHTML = phaseMarkup;
}

function renderDashboard() {
  state.activePhaseId = null;
  state.activeModuleId = null;

  elements.dashboardView.classList.remove("hidden");
  elements.moduleView.classList.add("hidden");
  elements.phaseKicker.textContent = "Painel";
  elements.pageTitle.textContent = state.contentIndex.title;
  elements.pageSubtitle.textContent =
    "Navegue pelas fases, acompanhe labs e exercicios, e retome o ponto exato em que voce parou.";
  elements.statusPill.textContent = "Visao geral";
  elements.statusPill.className = "status-pill";

  elements.phaseCards.innerHTML = state.contentIndex.phases
    .map((phase) => {
      const progress = getPhaseProgress(phase);
      const nextModule = phase.modules.find((module) => !isCompleted(module.id)) || phase.modules[0];

      return `
        <article class="phase-card panel">
          <p class="eyebrow">${escapeHtml(phase.shortTitle)}</p>
          <h3>${escapeHtml(phase.title)}</h3>
          <p>${escapeHtml(phase.description)}</p>
          <div class="progress-track">
            <div class="progress-fill" style="width:${progress.percent}%"></div>
          </div>
          <div class="card-footer">
            <span>${progress.completed}/${progress.total} etapas</span>
            <a href="#/module/${encodeURIComponent(nextModule.id)}">Abrir</a>
          </div>
        </article>
      `;
    })
    .join("");

  refreshUI();
}

function renderPhaseOverview(phaseId) {
  const phase = state.phaseMap.get(phaseId);
  if (!phase) {
    renderDashboard();
    return;
  }

  state.activePhaseId = phase.id;
  state.activeModuleId = null;
  elements.dashboardView.classList.remove("hidden");
  elements.moduleView.classList.add("hidden");

  const progress = getPhaseProgress(phase);
  elements.phaseKicker.textContent = "Fase";
  elements.pageTitle.textContent = phase.title;
  elements.pageSubtitle.textContent = phase.description;
  elements.statusPill.textContent = `${progress.completed}/${progress.total} concluidos`;
  elements.statusPill.className = "status-pill";

  elements.phaseCards.innerHTML = phase.modules
    .map((module, index) => {
      const status = getModuleStatus(module.id);
      return `
        <article class="phase-card panel">
          <p class="eyebrow">Modulo ${String(index + 1).padStart(2, "0")}</p>
          <h3>${escapeHtml(module.title)}</h3>
          <p>${escapeHtml(status.label)}</p>
          <div class="card-footer">
            <span>${status.checkpoints}/${DEFAULT_CHECKPOINTS.length} checkpoints</span>
            <a href="#/module/${encodeURIComponent(module.id)}">Ler modulo</a>
          </div>
        </article>
      `;
    })
    .join("");

  refreshUI();
}

async function renderModule(moduleId) {
  const module = state.moduleMap.get(moduleId);
  if (!module) {
    renderDashboard();
    return;
  }

  state.activeModuleId = moduleId;
  state.activePhaseId = module.phaseId;
  state.progress.currentModule = moduleId;
  touchProgress();
  persistProgress();

  elements.dashboardView.classList.add("hidden");
  elements.moduleView.classList.remove("hidden");
  elements.phaseKicker.textContent = module.phaseTitle;
  elements.pageTitle.textContent = module.title;
  elements.pageSubtitle.textContent = "Leitura da fase, checkpoints, perguntas e anotacoes do aluno.";
  elements.moduleContent.innerHTML = "<p class=\"empty-state\">Carregando modulo...</p>";
  elements.moduleQuestions.classList.add("hidden");
  elements.questionsList.innerHTML = "";
  scrollToModuleTop();

  const phase = state.phaseMap.get(module.phaseId);
  const moduleIndex = phase.modules.findIndex((item) => item.id === moduleId) + 1;
  const phaseProgress = getPhaseProgress(phase);
  const status = getModuleStatus(moduleId);

  elements.moduleMeta.innerHTML = `
    <span><strong>Fase:</strong> ${escapeHtml(module.phaseTitle)}</span>
    <span><strong>Posicao:</strong> ${moduleIndex}/${phase.modules.length}</span>
    <span><strong>Checkpoints:</strong> ${status.checkpoints}/${DEFAULT_CHECKPOINTS.length}</span>
    <span><strong>Fase concluida:</strong> ${phaseProgress.completed}/${phaseProgress.total}</span>
  `;

  renderCheckpointList(moduleId);
  elements.moduleNotes.value = state.progress.notes[moduleId] || "";

  try {
    const response = await fetch(module.path);
    if (!response.ok) {
      throw new Error(`Falha ao carregar ${module.path}`);
    }

    const markdown = await response.text();
    elements.moduleContent.innerHTML = renderMarkdown(markdown, module.path);
    await renderMermaidDiagrams();
    renderQuestions(moduleId);
  } catch (error) {
    elements.moduleContent.innerHTML = `
      <p class="empty-state">
        Nao foi possivel carregar o modulo. Sirva a pasta por HTTP em vez de abrir o arquivo diretamente no navegador.
      </p>
      <p class="empty-state">${escapeHtml(error.message)}</p>
    `;
  }

  refreshUI();
}

function renderCheckpointList(moduleId) {
  const current = state.progress.checkpoints[moduleId] || {};
  elements.checkpointList.innerHTML = DEFAULT_CHECKPOINTS
    .map(
      (checkpoint) => `
        <label class="checkpoint-item">
          <input
            type="checkbox"
            data-checkpoint="${checkpoint.key}"
            ${current[checkpoint.key] ? "checked" : ""}
          />
          <span>${escapeHtml(checkpoint.label)}</span>
        </label>
      `
    )
    .join("");

  for (const input of elements.checkpointList.querySelectorAll("input")) {
    input.addEventListener("change", (event) => {
      const key = event.target.dataset.checkpoint;
      if (!state.progress.checkpoints[moduleId]) {
        state.progress.checkpoints[moduleId] = {};
      }
      state.progress.checkpoints[moduleId][key] = event.target.checked;
      state.progress.currentModule = moduleId;
      touchProgress();
      persistProgress();
      refreshUI();
    });
  }
}

function refreshUI() {
  renderNavigation();
  renderSummary();

  if (state.activeModuleId) {
    const status = getModuleStatus(state.activeModuleId);
    elements.statusPill.textContent = status.label;
    elements.statusPill.className = `status-pill ${status.className}`;
    elements.completeButton.textContent = isCompleted(state.activeModuleId)
      ? "Remover conclusao do modulo"
      : "Marcar modulo como concluido";

    const nextModule = getNextModuleId(state.activeModuleId);
    elements.nextButton.disabled = !nextModule;
  }
}

function renderSummary() {
  const total = state.moduleOrder.length;
  const completed = state.progress.completedModules.filter((moduleId) => state.moduleMap.has(moduleId)).length;
  const percent = total === 0 ? 0 : Math.round((completed / total) * 100);
  const studentName = (state.progress.studentName || "").trim();

  elements.overallProgressBar.style.width = `${percent}%`;
  elements.overallProgressLabel.textContent = `${percent}%`;
  elements.overallProgressText.textContent = `${completed} de ${total} etapas concluidas`;
  elements.studentName.value = studentName;
  elements.studentProgressOwner.textContent = studentName
    ? `Progresso de ${studentName}`
    : "Progresso local sem identificacao";
}

function getPhaseProgress(phase) {
  const total = phase.modules.length;
  const completed = phase.modules.filter((module) => isCompleted(module.id)).length;
  const percent = total === 0 ? 0 : Math.round((completed / total) * 100);
  return { total, completed, percent };
}

function getModuleStatus(moduleId) {
  const checkpointMap = state.progress.checkpoints[moduleId] || {};
  const checkpoints = DEFAULT_CHECKPOINTS.filter((item) => checkpointMap[item.key]).length;

  if (isCompleted(moduleId)) {
    return { label: "Concluido", className: "done", checkpoints };
  }

  if (checkpoints > 0 || (state.progress.notes[moduleId] || "").trim()) {
    return { label: "Em andamento", className: "partial", checkpoints };
  }

  return { label: "Nao iniciado", className: "", checkpoints };
}

function getNextModuleId(moduleId) {
  const index = state.moduleOrder.indexOf(moduleId);
  if (index === -1 || index === state.moduleOrder.length - 1) {
    return null;
  }
  return state.moduleOrder[index + 1];
}

function isCompleted(moduleId) {
  return state.progress.completedModules.includes(moduleId);
}

function exportProgress() {
  const payload = JSON.stringify(state.progress, null, 2);
  const blob = new Blob([payload], { type: "application/json" });
  const url = URL.createObjectURL(blob);
  const anchor = document.createElement("a");
  anchor.href = url;
  anchor.download = "progresso-treinamento.json";
  anchor.click();
  URL.revokeObjectURL(url);
}

async function importProgress(event) {
  const file = event.target.files?.[0];
  if (!file) return;

  try {
    const text = await file.text();
    const parsed = JSON.parse(text);
    state.progress = normalizeProgress(parsed);
    persistProgress();
    if (state.activeModuleId) {
      renderModule(state.activeModuleId);
    } else {
      syncRoute();
    }
  } catch (error) {
    window.alert("Nao foi possivel importar o arquivo de progresso.");
  } finally {
    event.target.value = "";
  }
}

function loadProgress() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (!raw) return createEmptyProgress();
    return normalizeProgress(JSON.parse(raw));
  } catch {
    return createEmptyProgress();
  }
}

function persistProgress() {
  localStorage.setItem(STORAGE_KEY, JSON.stringify(state.progress));
}

function createEmptyProgress() {
  return {
    studentName: "",
    currentModule: null,
    completedModules: [],
    notes: {},
    questionAnswers: {},
    checkpoints: {},
    updatedAt: null
  };
}

function normalizeProgress(data) {
  return {
    studentName: typeof data?.studentName === "string" ? data.studentName.trim() : "",
    currentModule: typeof data?.currentModule === "string" ? data.currentModule : null,
    completedModules: Array.isArray(data?.completedModules)
      ? uniqueList(data.completedModules.filter((item) => typeof item === "string"))
      : [],
    notes: typeof data?.notes === "object" && data.notes !== null ? data.notes : {},
    questionAnswers:
      typeof data?.questionAnswers === "object" && data.questionAnswers !== null
        ? data.questionAnswers
        : {},
    checkpoints:
      typeof data?.checkpoints === "object" && data.checkpoints !== null ? data.checkpoints : {},
    updatedAt: typeof data?.updatedAt === "string" ? data.updatedAt : null
  };
}

function touchProgress() {
  state.progress.updatedAt = new Date().toISOString();
}

function uniqueList(items) {
  return [...new Set(items)];
}

function renderMarkdown(markdown, sourcePath) {
  const lines = markdown.replace(/\r/g, "").split("\n");
  const html = [];
  let paragraph = [];
  let listType = null;
  let codeFence = null;
  let codeLines = [];
  let quoteLines = [];
  let tableRows = [];

  const flushParagraph = () => {
    if (!paragraph.length) return;
    html.push(`<p>${renderInline(paragraph.join(" "))}</p>`);
    paragraph = [];
  };

  const flushList = () => {
    if (!listType) return;
    html.push(`</${listType}>`);
    listType = null;
  };

  const flushTable = () => {
    if (!tableRows.length) return;

    const rows = tableRows.map(parseTableRow);
    const header = rows[0] || [];
    const bodyRows = rows.slice(isTableSeparator(tableRows[1] || "") ? 2 : 1);
    const alignments = parseTableAlignment(tableRows[1] || "", header.length);

    html.push("<div class=\"table-scroll\"><table>");
    html.push(
      `<thead><tr>${header
        .map((cell, index) => `<th${renderAlignment(alignments[index])}>${renderInline(cell)}</th>`)
        .join("")}</tr></thead>`
    );

    if (bodyRows.length) {
      html.push("<tbody>");
      for (const row of bodyRows) {
        html.push(
          `<tr>${header
            .map((_, index) => `<td${renderAlignment(alignments[index])}>${renderInline(row[index] || "")}</td>`)
            .join("")}</tr>`
        );
      }
      html.push("</tbody>");
    }

    html.push("</table></div>");
    tableRows = [];
  };

  const flushQuote = () => {
    if (!quoteLines.length) return;
    const quoteText = quoteLines.join("\n");
    html.push(`<blockquote>${renderMarkdown(quoteText, sourcePath)}</blockquote>`);
    quoteLines = [];
  };

  const flushCode = () => {
    if (codeFence === null) return;
    const rawCode = codeLines.join("\n");
    if (codeFence === "mermaid") {
      html.push(`<div class="mermaid">${escapeHtml(rawCode)}</div>`);
    } else {
      const code = escapeHtml(rawCode);
      html.push(`<pre><code class="language-${codeFence}">${code}</code></pre>`);
    }
    codeFence = null;
    codeLines = [];
  };

  for (const line of lines) {
    const codeMatch = line.match(/^```(.*)$/);
    if (codeMatch) {
      flushParagraph();
      flushList();
      flushQuote();
      flushTable();
      if (codeFence !== null) {
        flushCode();
      } else {
        codeFence = codeMatch[1].trim();
      }
      continue;
    }

    if (codeFence !== null) {
      codeLines.push(line);
      continue;
    }

    if (!line.trim()) {
      flushParagraph();
      flushList();
      flushQuote();
      flushTable();
      continue;
    }

    if (line.startsWith("> ")) {
      flushParagraph();
      flushList();
      flushTable();
      quoteLines.push(line.slice(2));
      continue;
    }

    flushQuote();

    if (isTableLine(line)) {
      flushParagraph();
      flushList();
      tableRows.push(line);
      continue;
    }

    flushTable();

    if (/^---+$/.test(line.trim())) {
      flushParagraph();
      flushList();
      html.push("<hr />");
      continue;
    }

    const headingMatch = line.match(/^(#{1,6})\s+(.*)$/);
    if (headingMatch) {
      flushParagraph();
      flushList();
      const level = headingMatch[1].length;
      html.push(`<h${level}>${renderInline(headingMatch[2])}</h${level}>`);
      continue;
    }

    const orderedMatch = line.match(/^\d+\.\s+(.*)$/);
    if (orderedMatch) {
      flushParagraph();
      if (listType !== "ol") {
        flushList();
        listType = "ol";
        html.push("<ol>");
      }
      html.push(`<li>${renderInline(orderedMatch[1])}</li>`);
      continue;
    }

    const taskMatch = line.match(/^-\s+\[([ xX])\]\s+(.*)$/);
    if (taskMatch) {
      flushParagraph();
      if (listType !== "ul") {
        flushList();
        listType = "ul";
        html.push("<ul>");
      }
      const checked = taskMatch[1].toLowerCase() === "x" ? " checked" : "";
      html.push(
        `<li class="task-list-item"><input type="checkbox" disabled${checked} /> ${renderInline(taskMatch[2])}</li>`
      );
      continue;
    }

    const unorderedMatch = line.match(/^-\s+(.*)$/);
    if (unorderedMatch) {
      flushParagraph();
      if (listType !== "ul") {
        flushList();
        listType = "ul";
        html.push("<ul>");
      }
      html.push(`<li>${renderInline(unorderedMatch[1])}</li>`);
      continue;
    }

    paragraph.push(line.trim());
  }

  flushParagraph();
  flushList();
  flushQuote();
  flushTable();
  flushCode();

  return html.join("\n");
}

function isTableLine(line) {
  return /^\s*\|.*\|\s*$/.test(line);
}

function isTableSeparator(line) {
  if (!isTableLine(line)) return false;
  return parseTableRow(line).every((cell) => /^:?-{3,}:?$/.test(cell.trim()));
}

function parseTableRow(line) {
  return line
    .trim()
    .replace(/^\|/, "")
    .replace(/\|$/, "")
    .split("|")
    .map((cell) => cell.trim());
}

function parseTableAlignment(separatorLine, columnCount) {
  if (!isTableSeparator(separatorLine)) return Array(columnCount).fill("");

  return parseTableRow(separatorLine).map((cell) => {
    const value = cell.trim();
    if (value.startsWith(":") && value.endsWith(":")) return "center";
    if (value.endsWith(":")) return "right";
    if (value.startsWith(":")) return "left";
    return "";
  });
}

function renderAlignment(alignment) {
  return alignment ? ` style="text-align:${alignment}"` : "";
}

function renderInline(text) {
  let output = escapeHtml(text);

  output = output.replace(
    /!\[([^\]]*)\]\(([^)]+)\)/g,
    (_, alt, url) => `<img src="${escapeAttribute(resolveRelativeAsset(url))}" alt="${escapeAttribute(alt)}" />`
  );

  output = output.replace(
    /\[([^\]]+)\]\(([^)]+)\)/g,
    (_, label, url) => `<a href="${escapeAttribute(resolveRelativeAsset(url))}" target="_blank" rel="noreferrer">${escapeHtml(label)}</a>`
  );

  output = output.replace(/`([^`]+)`/g, "<code>$1</code>");
  output = output.replace(/\*\*([^*]+)\*\*/g, "<strong>$1</strong>");
  output = output.replace(/\*([^*]+)\*/g, "<em>$1</em>");

  return output;
}

function resolveRelativeAsset(url) {
  if (/^(https?:|#|mailto:)/.test(url)) {
    return url;
  }

  const module = state.activeModuleId ? state.moduleMap.get(state.activeModuleId) : null;
  const basePath = module ? module.path : "./";
  return new URL(url, new URL(basePath, window.location.href)).toString();
}

function escapeHtml(value) {
  return String(value)
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;");
}

function escapeAttribute(value) {
  return escapeHtml(value);
}

async function renderMermaidDiagrams() {
  const nodes = elements.moduleContent.querySelectorAll(".mermaid");
  if (!nodes.length) return;

  try {
    const mermaid = await getMermaid();
    await mermaid.run({ nodes: [...nodes] });
  } catch (error) {
    for (const node of nodes) {
      node.classList.add("mermaid-fallback");
    }
    console.error("Falha ao renderizar Mermaid:", error);
  }
}

async function getMermaid() {
  if (!mermaidLoader) {
    mermaidLoader = import("https://cdn.jsdelivr.net/npm/mermaid@11/dist/mermaid.esm.min.mjs")
      .then((module) => {
        const mermaid = module.default ?? module;
        mermaid.initialize({
          startOnLoad: false,
          securityLevel: "loose",
          theme: "neutral"
        });
        return mermaid;
      });
  }

  return mermaidLoader;
}

function scrollToModuleTop() {
  window.scrollTo({ top: 0, left: 0, behavior: "auto" });
  elements.moduleView.scrollIntoView({ block: "start", behavior: "auto" });
}

function renderQuestions(moduleId) {
  const questions = state.questionsIndex?.modules?.[moduleId] || [];
  if (!questions.length) {
    elements.moduleQuestions.classList.add("hidden");
    elements.questionsList.innerHTML = "";
    return;
  }

  const answers = state.progress.questionAnswers[moduleId] || {};
  elements.moduleQuestions.classList.remove("hidden");
  elements.questionsList.innerHTML = questions
    .map((question, index) => {
      const saved = answers[question.id] || {};
      const assessment = saved.selfAssessment || "";
      return `
        <article class="question-card">
          <div class="question-head">
            <span class="question-index">Pergunta ${index + 1}</span>
            <span class="question-tag">${escapeHtml(question.difficulty || "geral")}</span>
          </div>
          <h4>${escapeHtml(question.prompt)}</h4>
          <textarea
            class="question-answer-input"
            data-question-answer="${escapeAttribute(question.id)}"
            rows="5"
            placeholder="Escreva sua resposta aqui."
          >${escapeHtml(saved.answer || "")}</textarea>
          <div class="question-actions">
            <button
              class="secondary-button question-toggle-answer"
              type="button"
              data-question-toggle="${escapeAttribute(question.id)}"
            >
              Ver resposta esperada
            </button>
            <select class="question-assessment" data-question-assessment="${escapeAttribute(question.id)}">
              <option value="">Autoavaliacao</option>
              <option value="Acertei" ${assessment === "Acertei" ? "selected" : ""}>Acertei</option>
              <option value="Parcial" ${assessment === "Parcial" ? "selected" : ""}>Parcial</option>
              <option value="Revisar" ${assessment === "Revisar" ? "selected" : ""}>Revisar</option>
            </select>
          </div>
          <div class="question-expected hidden" data-question-expected="${escapeAttribute(question.id)}">
            <strong>Resposta esperada</strong>
            <p>${escapeHtml(question.expected)}</p>
          </div>
        </article>
      `;
    })
    .join("");

  bindQuestionEvents(moduleId);
}

function bindQuestionEvents(moduleId) {
  for (const input of elements.questionsList.querySelectorAll("[data-question-answer]")) {
    input.addEventListener("blur", (event) => {
      const questionId = event.target.dataset.questionAnswer;
      updateQuestionProgress(moduleId, questionId, { answer: event.target.value.trim() });
    });
  }

  for (const select of elements.questionsList.querySelectorAll("[data-question-assessment]")) {
    select.addEventListener("change", (event) => {
      const questionId = event.target.dataset.questionAssessment;
      updateQuestionProgress(moduleId, questionId, { selfAssessment: event.target.value });
    });
  }

  for (const button of elements.questionsList.querySelectorAll("[data-question-toggle]")) {
    button.addEventListener("click", (event) => {
      const questionId = event.target.dataset.questionToggle;
      const expected = elements.questionsList.querySelector(
        `[data-question-expected="${CSS.escape(questionId)}"]`
      );
      const isHidden = expected.classList.contains("hidden");
      expected.classList.toggle("hidden");
      event.target.textContent = isHidden ? "Ocultar resposta esperada" : "Ver resposta esperada";
    });
  }
}

function updateQuestionProgress(moduleId, questionId, patch) {
  if (!state.progress.questionAnswers[moduleId]) {
    state.progress.questionAnswers[moduleId] = {};
  }
  const current = state.progress.questionAnswers[moduleId][questionId] || {};
  state.progress.questionAnswers[moduleId][questionId] = {
    ...current,
    ...patch
  };
  state.progress.currentModule = moduleId;
  touchProgress();
  persistProgress();
}
