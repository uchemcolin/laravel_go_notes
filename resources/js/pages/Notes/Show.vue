<!--
  Note detail page with edit and delete actions.
-->
<script setup lang="ts">
import { Head, Link, router } from '@inertiajs/vue3'

interface Note {
  id: number
  title: string
  body: string
  created_at: string
  updated_at: string
}

const props = defineProps<{
  note: Note
}>()

// Delete the note after confirmation, then redirect to /notes.
const destroy = () => {
  if (confirm('Are you sure you want to delete this note?')) {
    router.delete(`/notes/${props.note.id}`)
  }
}
</script>

<template>
  <Head :title="props.note.title" />

  <div class="min-h-screen bg-base-200 p-6">
    <div class="max-w-3xl mx-auto">
      <Link href="/notes" class="link link-primary text-sm mb-4 inline-block">
        &larr; Back to Notes
      </Link>

      <div class="card bg-base-100 shadow-xl">
        <div class="card-body">
          <h1 class="card-title text-2xl">{{ props.note.title }}</h1>

          <p class="text-base-content/70 whitespace-pre-wrap mt-4">
            {{ props.note.body }}
          </p>

          <div class="divider"></div>

          <p class="text-xs text-base-content/50">
            Created: {{ new Date(props.note.created_at).toLocaleString() }}
          </p>
          <p class="text-xs text-base-content/50">
            Updated: {{ new Date(props.note.updated_at).toLocaleString() }}
          </p>

          <!-- Actions -->
          <div class="flex gap-2 mt-4">
            <Link :href="`/notes/${props.note.id}/edit`" class="btn btn-sm btn-outline">
              Edit
            </Link>
            <button class="btn btn-sm btn-error" @click="destroy">Delete</button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>