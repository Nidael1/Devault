<template>
  <div id="app">
    <aside class="sidebar">
      <div class="sidebar-header">
        <span class="app-title">DevVault</span>
      </div>

      <div class="sidebar-body">
        <div
          v-for="project in projects"
          :key="project.id"
          class="project-item"
          :class="{ active: selectedProject?.id === project.id }"
          @click="selectProject(project)"
        >
          {{ project.name }}
        </div>

        <p v-if="projects.length === 0" class="empty-state">
          Sin proyectos aún
        </p>
      </div>

      <div class="sidebar-footer">
        <button class="btn-new" @click="showModal = true">
          + Nuevo proyecto
        </button>
      </div>
    </aside>

    <main class="main-area">
      <div v-if="!selectedProject" class="no-selection">
        <p>Selecciona o crea un proyecto para comenzar</p>
      </div>

      <div v-else class="project-view">
        <h2 class="project-title">{{ selectedProject.name }}</h2>

        <p class="project-meta">
          Creado: {{ selectedProject.created_at }}
        </p>

        <p class="project-status">
          Estado: {{ selectedProject.status }}
        </p>

        <div class="section">
          <label class="section-label">Resumen del proyecto</label>

          <textarea
            v-model="summaryDraft"
            class="summary-input"
            placeholder="¿De qué trata este proyecto? ¿Qué problema resuelve?"
            rows="6"
          />

          <div class="summary-actions">
            <button class="btn-save" @click="saveSummary">
              Guardar resumen
            </button>

            <span v-if="savedMsg" class="saved-msg">
              ✓ Guardado
            </span>
          </div>
        </div>
      </div>
    </main>

    <!-- Modal nuevo proyecto -->
    <div v-if="showModal" class="modal-overlay" @click.self="closeModal">
      <div class="modal">
        <h3>Nuevo proyecto</h3>

        <input
          v-model="newProjectName"
          class="modal-input"
          placeholder="Nombre del proyecto"
          @keyup.enter="createProject"
          autofocus
        />

        <div class="modal-actions">
          <button class="btn-cancel" @click="closeModal">
            Cancelar
          </button>

          <button class="btn-confirm" @click="createProject">
            Crear
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import {
  GetAllProjects,
  CreateProject,
  UpdateProjectSummary
} from '../wailsjs/go/main/App'

const projects = ref([])
const selectedProject = ref(null)
const summaryDraft = ref('')
const showModal = ref(false)
const newProjectName = ref('')
const savedMsg = ref(false)

onMounted(async () => {
  await loadProjects()
})

async function loadProjects() {
  try {
    const result = await GetAllProjects()
    projects.value = result || []
  } catch (error) {
    console.error('Error al cargar proyectos:', error)
    projects.value = []
  }
}

function selectProject(project) {
  selectedProject.value = project
  summaryDraft.value = project.summary || ''
  savedMsg.value = false
}

async function createProject() {
  const name = newProjectName.value.trim()

  if (!name) {
    return
  }

  try {
    const created = await CreateProject(name)

    projects.value.unshift(created)
    selectProject(created)

    newProjectName.value = ''
    showModal.value = false
  } catch (error) {
    console.error('Error al crear proyecto:', error)
  }
}

async function saveSummary() {
  if (!selectedProject.value) {
    return
  }

  try {
    await UpdateProjectSummary(selectedProject.value.id, summaryDraft.value)

    selectedProject.value.summary = summaryDraft.value
    savedMsg.value = true

    setTimeout(() => {
      savedMsg.value = false
    }, 2000)
  } catch (error) {
    console.error('Error al guardar resumen:', error)
  }
}

function closeModal() {
  showModal.value = false
  newProjectName.value = ''
}
</script>

<style>
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

body {
  font-family: 'Segoe UI', sans-serif;
  background: #0f0f0f;
  color: #e0e0e0;
  height: 100vh;
  overflow: hidden;
}

#app {
  display: flex;
  height: 100vh;
}

/* SIDEBAR */
.sidebar {
  width: 220px;
  min-width: 220px;
  background: #161616;
  border-right: 1px solid #2a2a2a;
  display: flex;
  flex-direction: column;
}

.sidebar-header {
  padding: 16px;
  border-bottom: 1px solid #2a2a2a;
}

.app-title {
  font-size: 16px;
  font-weight: 700;
  letter-spacing: 1px;
  color: #ffffff;
}

.sidebar-body {
  flex: 1;
  padding: 8px;
  overflow-y: auto;
}

.project-item {
  padding: 8px 10px;
  border-radius: 6px;
  cursor: pointer;
  font-size: 13px;
  color: #aaa;
  transition: all 0.15s;
  margin-bottom: 2px;
}

.project-item:hover {
  background: #1e1e1e;
  color: #fff;
}

.project-item.active {
  background: #1e1e1e;
  color: #fff;
  border-left: 2px solid #4f8ef7;
  padding-left: 8px;
}

.empty-state {
  font-size: 12px;
  color: #555;
  text-align: center;
  margin-top: 24px;
}

.sidebar-footer {
  padding: 12px;
  border-top: 1px solid #2a2a2a;
}

.btn-new {
  width: 100%;
  padding: 8px;
  background: #1e1e1e;
  color: #aaa;
  border: 1px solid #333;
  border-radius: 6px;
  cursor: pointer;
  font-size: 13px;
  transition: all 0.15s;
}

.btn-new:hover {
  background: #252525;
  color: #fff;
  border-color: #555;
}

/* MAIN */
.main-area {
  flex: 1;
  overflow-y: auto;
  background: #0f0f0f;
}

.no-selection {
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
}

.no-selection p {
  color: #444;
  font-size: 14px;
}

.project-view {
  padding: 32px;
  max-width: 720px;
}

.project-title {
  font-size: 22px;
  font-weight: 700;
  color: #fff;
  margin-bottom: 4px;
}

.project-meta {
  font-size: 12px;
  color: #555;
  margin-bottom: 10px;
}

.project-status {
  display: inline-block;
  font-size: 12px;
  color: #8ab4f8;
  background: #162033;
  border: 1px solid #263a5f;
  border-radius: 999px;
  padding: 4px 10px;
  margin-bottom: 24px;
}

.section {
  margin-bottom: 24px;
}

.section-label {
  display: block;
  font-size: 12px;
  color: #666;
  text-transform: uppercase;
  letter-spacing: 0.5px;
  margin-bottom: 8px;
}

.summary-input {
  width: 100%;
  background: #161616;
  border: 1px solid #2a2a2a;
  border-radius: 6px;
  color: #e0e0e0;
  font-size: 14px;
  padding: 12px;
  resize: vertical;
  font-family: inherit;
  line-height: 1.6;
}

.summary-input:focus {
  outline: none;
  border-color: #4f8ef7;
}

.summary-actions {
  display: flex;
  align-items: center;
  margin-top: 10px;
}

.btn-save {
  padding: 8px 16px;
  background: #4f8ef7;
  color: #fff;
  border: none;
  border-radius: 6px;
  cursor: pointer;
  font-size: 13px;
  transition: background 0.15s;
}

.btn-save:hover {
  background: #3a7de0;
}

.saved-msg {
  margin-left: 10px;
  font-size: 12px;
  color: #4caf50;
}

/* MODAL */
.modal-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.6);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 100;
}

.modal {
  background: #1a1a1a;
  border: 1px solid #2a2a2a;
  border-radius: 10px;
  padding: 24px;
  width: 320px;
}

.modal h3 {
  font-size: 15px;
  color: #fff;
  margin-bottom: 16px;
}

.modal-input {
  width: 100%;
  background: #111;
  border: 1px solid #333;
  border-radius: 6px;
  color: #e0e0e0;
  font-size: 14px;
  padding: 10px 12px;
  font-family: inherit;
}

.modal-input:focus {
  outline: none;
  border-color: #4f8ef7;
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  margin-top: 16px;
}

.btn-cancel {
  padding: 7px 14px;
  background: transparent;
  color: #777;
  border: 1px solid #333;
  border-radius: 6px;
  cursor: pointer;
  font-size: 13px;
}

.btn-cancel:hover {
  color: #aaa;
}

.btn-confirm {
  padding: 7px 14px;
  background: #4f8ef7;
  color: #fff;
  border: none;
  border-radius: 6px;
  cursor: pointer;
  font-size: 13px;
}

.btn-confirm:hover {
  background: #3a7de0;
}
</style>