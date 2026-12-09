<!--
  Edit note page with file replacement and removal.
-->
<script setup lang="ts">
import { Head, Link, useForm } from '@inertiajs/vue3'

interface Note {
  id: number
  title: string
  body: string
  file_path?: string
  created_at: string
  updated_at: string
}

const props = defineProps<{
  note: Note
}>()

// Pre-fill the form, including the remove_file flag.
const form = useForm({
  title: props.note.title,
  body: props.note.body,
  file: null as File | null,
  remove_file: false,
})

const onFileChange = (e: Event) => {
  const target = e.target as HTMLInputElement
  form.file = target.files?.[0] ?? null
  // If a new file is chosen, uncheck remove_file.
  if (form.file) {
    form.remove_file = false
  }
}

const submit = () => {
  form.put(`/notes/${props.note.id}`, {
    forceFormData: true, // required for file uploads on PUT
  })
}
</script>

<template>
  <Head :title="`Edit: ${props.note.title}`" />

  <div class="min-h-screen bg-base-200 p-6">
    <div class="max-w-3xl mx-auto">
      <Link :href="`/notes/${props.note.id}`" class="link link-primary text-sm mb-4 inline-block">
        &larr; Back to Note
      </Link>

      <div class="card bg-base-100 shadow-xl">
        <div class="card-body">
          <h1 class="card-title text-2xl">Edit Note</h1>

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

            <!-- Existing image display -->
            <div v-if="props.note.file_path && !form.remove_file" class="mb-4">
              <p class="text-sm mb-2">Current Image:</p>
              <img
                :src="`/storage/${props.note.file_path}`"
                alt="Note image"
                class="w-full max-w-md h-auto rounded-lg shadow mb-3 object-contain"
              />
            </div>

            <!-- File replacement input -->
            <div class="form-control mb-4">
              <label class="label">
                <span class="label-text">
                  {{ props.note.file_path ? 'Replace Image (optional, max 2MB)' : 'Add Image (optional, max 2MB)' }}
                </span>
              </label>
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

            <!-- Remove existing file checkbox -->
            <div v-if="props.note.file_path" class="form-control mb-4">
              <label class="label cursor-pointer justify-start gap-2">
                <input
                  v-model="form.remove_file"
                  type="checkbox"
                  class="checkbox checkbox-error"
                  @change="form.file = null"
                />
                <span class="label-text text-error">Remove current image</span>
              </label>
            </div>

            <div class="flex gap-2">
              <button type="submit" class="btn btn-primary" :disabled="form.processing">
                {{ form.processing ? 'Saving...' : 'Save Changes' }}
              </button>
              <Link :href="`/notes/${props.note.id}`" class="btn btn-ghost">Cancel</Link>
            </div>
          </form>
        </div>
      </div>
    </div>
  </div>
</template>