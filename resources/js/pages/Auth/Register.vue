<!--
  Registration page component.
  Receives no required props; Inertia's shared props (name, status)
  are available on $page.props if needed.
-->
<script setup lang="ts">
import { Head, Link, useForm } from '@inertiajs/vue3'

// useForm manages form state, submission, and validation errors.
// The keys must match the json tags in RegisterForm (name, email, password).
const form = useForm({
  name: '',
  email: '',
  password: '',
})

// Called when the user submits the form.
// Inertia sends a POST request to /register with the form data.
// Server-side validation errors are automatically populated into form.errors.
const submit = () => {
  form.post('/register')
}
</script>

<template>
  <Head title="Register" />

  <div class="min-h-screen flex items-center justify-center bg-base-200">
    <div class="card w-full max-w-md bg-base-100 shadow-xl">
      <div class="card-body">
        <h1 class="card-title text-2xl mb-4">Create Account</h1>

        <form @submit.prevent="submit">
          <!-- Name field -->
          <div class="form-control mb-4">
            <label class="label" for="name">
              <span class="label-text">Name</span>
            </label>
            <input
              id="name"
              v-model="form.name"
              type="text"
              class="input input-bordered w-full"
              :class="{ 'input-error': form.errors.name }"
              required
            />
            <p v-if="form.errors.name" class="text-error text-sm mt-1">
              {{ form.errors.name }}
            </p>
          </div>

          <!-- Email field -->
          <div class="form-control mb-4">
            <label class="label" for="email">
              <span class="label-text">Email</span>
            </label>
            <input
              id="email"
              v-model="form.email"
              type="email"
              class="input input-bordered w-full"
              :class="{ 'input-error': form.errors.email }"
              required
            />
            <p v-if="form.errors.email" class="text-error text-sm mt-1">
              {{ form.errors.email }}
            </p>
          </div>

          <!-- Password field -->
          <div class="form-control mb-6">
            <label class="label" for="password">
              <span class="label-text">Password</span>
            </label>
            <input
              id="password"
              v-model="form.password"
              type="password"
              class="input input-bordered w-full"
              :class="{ 'input-error': form.errors.password }"
              required
            />
            <p v-if="form.errors.password" class="text-error text-sm mt-1">
              {{ form.errors.password }}
            </p>
          </div>

          <!-- Submit button disables while the request is in flight -->
          <button
            type="submit"
            class="btn btn-primary w-full"
            :disabled="form.processing"
          >
            {{ form.processing ? 'Creating account...' : 'Register' }}
          </button>
        </form>

        <p class="text-center mt-4 text-sm">
          Already have an account?
          <Link href="/login" class="link link-primary">Log in</Link>
        </p>
      </div>
    </div>
  </div>
</template>