<!--
  Login page with a link to the forgot-password flow.
-->
<script setup lang="ts">
import { Head, Link, useForm } from '@inertiajs/vue3'

const form = useForm({
  email: '',
  password: '',
  remember: false,
})

const submit = () => {
  form.post('/login')
}
</script>

<template>
  <Head title="Login" />
  <div class="min-h-screen flex items-center justify-center bg-base-200">
    <div class="card w-full max-w-md bg-base-100 shadow-xl">
      <div class="card-body">
        <h1 class="card-title text-2xl mb-4">Log In</h1>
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
          <div class="form-control mb-4">
            <label class="label"><span class="label-text">Password</span></label>
            <input
              v-model="form.password"
              type="password"
              class="input input-bordered w-full"
              :class="{ 'input-error': form.errors.password }"
              required
            />
            <p v-if="form.errors.password" class="text-error text-sm mt-1">{{ form.errors.password }}</p>
          </div>
          <label class="label cursor-pointer mb-4">
            <span class="label-text">Remember me</span>
            <input v-model="form.remember" type="checkbox" class="checkbox" />
          </label>
          <button type="submit" class="btn btn-primary w-full" :disabled="form.processing">
            {{ form.processing ? 'Logging in...' : 'Log In' }}
          </button>
        </form>
        <div class="flex justify-between mt-4 text-sm">
          <Link href="/register" class="link link-primary">Register</Link>
          <Link href="/forgot-password" class="link link-primary">Forgot Password?</Link>
        </div>
      </div>
    </div>
  </div>
</template>