<!--
  Notes list page with search, pagination, theme toggle, file upload, and logout.
-->
<script setup lang="ts">
import { Head, Link, router, useForm } from '@inertiajs/vue3'
import { ref } from 'vue'

interface Note {
  id: number
  title: string
  body: string
  file_path?: string
  created_at: string
}

interface PaginatedNotes {
  data: Note[]
  links: { url: string | null; label: string; active: boolean }[]
  current_page: number
  last_page: number
}

const props = defineProps<{
  notes: PaginatedNotes
  total: number
}>()

const search = ref('')

// useForm includes a `file` field for the optional image upload.
const form = useForm({
  title: '',
  body: '',
  file: null as File | null,
})

// Capture the selected file from the input.
const onFileChange = (e: Event) => {
  const target = e.target as HTMLInputElement
  form.file = target.files?.[0] ?? null
}

const submit = () => {
  form.post('/notes', {
    forceFormData: true, // ensures multipart/form-data for file uploads
    onSuccess: () => form.reset(),
  })
}

const doSearch = () => {
  router.get('/notes', { q: search.value }, { preserveState: true, replace: true })
}

const toggleTheme = () => {
  const html = document.documentElement
  const current = html.getAttribute('data-theme')
  const next = current === 'dark' ? 'light' : 'dark'
  html.setAttribute('data-theme', next)
  localStorage.setItem('theme', next)
}

// Log the user out via a POST to /logout, then Inertia follows the redirect.
const logout = () => {
  router.post('/logout')
}
</script>

<template>
  <Head title="My Notes" />

  <div class="min-h-screen bg-base-200 p-6">
    <div class="max-w-3xl mx-auto">
      <div class="flex items-center justify-between mb-6">
        <h1 class="text-3xl font-bold">My Notes</h1>
        <div class="flex items-center gap-4">
          <button class="btn btn-sm btn-ghost" @click="toggleTheme">
            <span v-if="$page.props.theme !== 'dark'">🌙</span>
            <span v-else>☀️</span>
          </button>
          <!-- Logout button: posts to /logout; the handler clears the session and redirects to /login. -->
          <button class="btn btn-sm btn-ghost text-error" @click="logout">
            Logout
          </button>
          <div class="stats shadow bg-base-100">
            <div class="stat">
              <div class="stat-title">Total</div>
              <div class="stat-value text-primary">{{ props.total }}</div>
            </div>
          </div>
        </div>
      </div>

      <!-- Search -->
      <div class="join w-full mb-6">
        <input
          v-model="search"
          type="text"
          placeholder="Search notes by title or body..."
          class="input input-bordered join-item w-full"
          @keyup.enter="doSearch"
        />
        <button class="btn btn-primary join-item" @click="doSearch">Search</button>
      </div>

      <!-- Create note form with file upload -->
      <div class="card bg-base-100 shadow-xl mb-8">
        <div class="card-body">
          <h2 class="card-title text-lg">New Note</h2>
          <form @submit.prevent="submit">
            <div class="form-control mb-4">
              <label class="label"><span class="label-text">Title</span></label>
              <input
                v-model="form.title"
                type="text"
                class="input input-bordered w-full"
                :class="{ 'input-error': form.errors.title }"
                required
              />
              <p v-if="form.errors.title" class="text-error text-sm mt-1">
                {{ form.errors.title }}
              </p>
            </div>
            <div class="form-control mb-4">
              <label class="label"><span class="label-text">Body</span></label>
              <textarea
                v-model="form.body"
                class="textarea textarea-bordered w-full h-32"
                :class="{ 'textarea-error': form.errors.body }"
                required
              ></textarea>
              <p v-if="form.errors.body" class="text-error text-sm mt-1">
                {{ form.errors.body }}
              </p>
            </div>
            <!-- File input (optional, images only, 2MB max) -->
            <div class="form-control mb-4">
              <label class="label"><span class="label-text">Image (optional, max 2MB)</span></label>
              <input
                type="file"
                accept="image/*"
                class="file-input file-input-bordered w-full"
                :class="{ 'file-input-error': form.errors.file }"
                @change="onFileChange"
              />
              <p v-if="form.errors.file" class="text-error text-sm mt-1">
                {{ form.errors.file }}
              </p>
            </div>
            <button type="submit" class="btn btn-primary" :disabled="form.processing">
              {{ form.processing ? 'Saving...' : 'Create Note' }}
            </button>
          </form>
        </div>
      </div>

      <!-- Notes list -->
      <div v-if="props.notes.data.length === 0" class="text-center text-base-content/60 py-10">
        No notes found. Create one above or try a different search.
      </div>

      <div v-else class="grid gap-4">
        <Link
          v-for="note in props.notes.data"
          :key="note.id"
          :href="`/notes/${note.id}`"
          class="card bg-base-100 shadow hover:shadow-lg transition-shadow"
        >
          <div class="card-body">
            <h3 class="card-title">{{ note.title }}</h3>
            <p class="text-base-content/70 line-clamp-2">{{ note.body }}</p>
            <!-- Show a small indicator if the note has an image -->
            <span v-if="note.file_path" class="text-xs text-primary">📎 Has image</span>
            <p class="text-xs text-base-content/50 mt-2">
              {{ new Date(note.created_at).toLocaleString() }}
            </p>
          </div>
        </Link>
      </div>

      <!-- Pagination -->
      <div v-if="props.notes.last_page > 1" class="flex justify-center mt-8">
        <div class="join">
          <template v-for="link in props.notes.links" :key="link.label">
            <Link
              v-if="link.url"
              :href="link.url"
              class="join-item btn"
              :class="{ 'btn-active': link.active }"
              v-html="link.label"
            />
            <button v-else class="join-item btn btn-disabled" v-html="link.label" />
          </template>
        </div>
      </div>
    </div>
  </div>
</template>