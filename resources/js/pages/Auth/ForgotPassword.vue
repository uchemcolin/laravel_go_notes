<!--
  Forgot password page.
  Shows a flash "status" message after the reset link is requested.
-->
<script setup lang="ts">
import { Head, Link, useForm, usePage } from '@inertiajs/vue3'

const page = usePage()

const form = useForm({ email: '' })

const submit = () => {
  form.post('/forgot-password', {
    onSuccess: () => form.reset('email'),
  })
}
</script>

<template>
  <Head title="Forgot Password" />
  <div class="min-h-screen flex items-center justify-center bg-base-200">
    <div class="card w-full max-w-md bg-base-100 shadow-xl">
      <div class="card-body">
        <h1 class="card-title text-2xl mb-4">Reset Password</h1>

        <!-- Flash message: shown after the reset link is requested. -->
        <div v-if="page.flash?.status" class="alert alert-success mb-4">
          {{ page.flash.status }}
        </div>

        <form @submit.prevent="submit">
          <div class="form-control mb-4">
            <label class="label"><span class="label-text">Email</span></label>
            <input
              v-model="form.email"
              type="email"
              class="input input-bordered w-full"
              :class="{ 'input-error': form.errors.email }"
              required
            />
            <p v-if="form.errors.email" class="text-error text-sm mt-1">{{ form.errors.email }}</p>
          </div>
          <button type="submit" class="btn btn-primary w-full" :disabled="form.processing">
            {{ form.processing ? 'Sending...' : 'Send Reset Link' }}
          </button>
        </form>
        <p class="text-center mt-4 text-sm">
          <Link href="/login" class="link link-primary">Back to Login</Link>
        </p>
      </div>
    </div>
  </div>
</template>