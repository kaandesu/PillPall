<template>
  <div class="flex min-h-screen items-center justify-center p-4">
    <Card class="w-full max-w-sm text-center">
      <CardHeader>
        <div class="flex justify-center mb-2">
          <div class="flex size-8 items-center justify-center rounded-lg bg-primary text-primary-foreground">
            <Icon name="lucide:pill" class="size-4" />
          </div>
        </div>
        <CardTitle>PillPal</CardTitle>
      </CardHeader>
      <CardContent class="space-y-4">
        <!-- Loading state -->
        <div v-if="pending" class="flex flex-col items-center gap-3 py-4">
          <Skeleton class="size-16 rounded-full" />
          <Skeleton class="h-4 w-32" />
        </div>

        <!-- Success state -->
        <div
          v-else-if="confirmed"
          v-motion
          :initial="{ opacity: 0, scale: 0.8 }"
          :enter="{ opacity: 1, scale: 1, transition: { duration: 400 } }"
          class="flex flex-col items-center gap-3 py-4"
        >
          <div class="flex size-16 items-center justify-center rounded-full bg-green-100">
            <Icon name="lucide:check" class="size-8 text-green-600" />
          </div>
          <div>
            <p class="text-lg font-semibold">Great job!</p>
            <p class="text-sm text-muted-foreground mt-1">Your pill has been marked as taken. Keep up the streak!</p>
          </div>
        </div>

        <!-- Already confirmed state -->
        <div
          v-else-if="alreadyConfirmed"
          class="flex flex-col items-center gap-3 py-4"
        >
          <div class="flex size-16 items-center justify-center rounded-full bg-blue-100">
            <Icon name="lucide:check-check" class="size-8 text-blue-600" />
          </div>
          <div>
            <p class="text-lg font-semibold">Already confirmed</p>
            <p class="text-sm text-muted-foreground mt-1">This pill was already marked as taken.</p>
          </div>
        </div>

        <!-- Error state -->
        <div
          v-else-if="error"
          class="flex flex-col items-center gap-3 py-4"
        >
          <div class="flex size-16 items-center justify-center rounded-full bg-red-100">
            <Icon name="lucide:x" class="size-8 text-red-600" />
          </div>
          <div>
            <p class="text-lg font-semibold">Link expired</p>
            <p class="text-sm text-muted-foreground mt-1">This confirmation link is invalid or has expired.</p>
          </div>
        </div>
      </CardContent>
      <CardFooter class="justify-center">
        <Button v-if="auth.isAuthenticated" as-child>
          <NuxtLink to="/dashboard">Go to dashboard</NuxtLink>
        </Button>
        <Button v-else variant="outline" as-child>
          <NuxtLink to="/auth/sign-in">Sign in</NuxtLink>
        </Button>
      </CardFooter>
    </Card>
  </div>
</template>

<script setup lang="ts">
definePageMeta({ layout: false })

const route = useRoute()
const config = useRuntimeConfig()
const auth = useAuthManager()

const pending = ref(true)
const confirmed = ref(false)
const alreadyConfirmed = ref(false)
const error = ref(false)

onMounted(async () => {
  try {
    const res = await $fetch<{ message: string }>(`/api/confirm/${route.params.token}`, {
      baseURL: config.public.apiUrl as string,
    })
    if (res?.message === 'already confirmed') {
      alreadyConfirmed.value = true
    } else {
      confirmed.value = true
    }
  } catch {
    error.value = true
  } finally {
    pending.value = false
  }
})
</script>
