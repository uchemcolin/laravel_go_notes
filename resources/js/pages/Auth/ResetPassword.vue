<script setup lang="ts">
import { Head, useForm } from '@inertiajs/vue3'

// Define the component props received from the backend.
// The reset token and email address are supplied by the password reset link.
const props = defineProps<{
  token: string
  email: string
}>()

// Initialize the password reset form with the provided token and email.
// The password field starts empty and will be filled in by the user.
const form = useForm({
  token: props.token,
  email: props.email,
  password: '',
})

// Submit the password reset form to the backend.
// Inertia handles the request, validation errors, and processing state.
const submit = () => {
  form.post('/reset-password')
}
</script>

<template>
  <Head title="Reset Password" />
  <div class="min-h-screen flex items-center justify-center bg-base-200">
    <div class="card w-full max-w-md bg-base-100 shadow-xl">
      <div class="card-body">
        <h1 class="card-title text-2xl mb-4">Set New Password</h1>
        <form @submit.prevent="submit">
          <div class="form-control mb-4">
            <label class="label"><span class="label-text">Email</span></label>
            <input v-model="form.email" type="email" class="input input-bordered w-full" readonly />
          </div>
          <div class="form-control mb-4">
            <label class="label"><span class="label-text">New Password</span></label>
            <input
              v-model="form.password"
              type="password"
              class="input input-bordered w-full"
              :class="{ 'input-error': form.errors.password }"
              required
            />
            <p v-if="form.errors.password" class="text-error text-sm mt-1">{{ form.errors.password }}</p>
          </div>
          <button type="submit" class="btn btn-primary w-full" :disabled="form.processing">
            {{ form.processing ? 'Resetting...' : 'Reset Password' }}
          </button>
        </form>
      </div>
    </div>
  </div>
</template>