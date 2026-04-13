<template>
  <div class="min-h-screen bg-background">
    <!-- Nav -->
    <nav class="fixed top-0 z-10 w-full border-b bg-background/80 backdrop-blur-sm">
      <div class="mx-auto flex h-14 max-w-5xl items-center justify-between px-4">
        <div class="flex items-center gap-2 font-semibold">
          <div class="flex size-7 items-center justify-center rounded-lg bg-primary text-primary-foreground">
            <Icon name="lucide:pill" class="size-4" />
          </div>
          PillPal
        </div>
        <div class="flex gap-2">
          <Button variant="ghost" as-child>
            <NuxtLink to="/auth/sign-in">Sign in</NuxtLink>
          </Button>
          <Button as-child>
            <NuxtLink to="/auth/sign-up">Get started</NuxtLink>
          </Button>
        </div>
      </div>
    </nav>

    <!-- Hero -->
    <section class="mx-auto flex max-w-5xl flex-col items-center px-4 pt-32 pb-20 text-center">
      <div
        v-motion
        :initial="{ opacity: 0, y: 30 }"
        :enter="{ opacity: 1, y: 0, transition: { duration: 500 } }"
        class="space-y-4"
      >
        <Badge variant="secondary" class="text-sm px-3 py-1">
          <Icon name="lucide:bell" class="size-3 mr-1" />
          Never miss a dose
        </Badge>
        <h1 class="text-5xl font-bold tracking-tight sm:text-6xl">
          Your personal <br />
          <span class="text-primary">pill accountability</span> buddy
        </h1>
        <p class="mx-auto max-w-xl text-lg text-muted-foreground">
          PillPal sends you an email reminder at the exact time you need to take your vitamins.
          One click to confirm. Track your streak. Stay consistent.
        </p>
        <div class="flex flex-wrap justify-center gap-3 pt-4">
          <Button size="lg" as-child>
            <NuxtLink to="/auth/sign-up">
              <Icon name="lucide:rocket" class="mr-2 size-4" />
              Start for free
            </NuxtLink>
          </Button>
          <Button size="lg" variant="outline" as-child>
            <NuxtLink to="/auth/sign-in">Sign in</NuxtLink>
          </Button>
        </div>
      </div>
    </section>

    <!-- Features -->
    <section class="mx-auto max-w-5xl px-4 pb-24">
      <div
        v-motion
        :initial="{ opacity: 0, y: 20 }"
        :enter="{ opacity: 1, y: 0, transition: { duration: 500, delay: 200 } }"
        class="grid gap-6 sm:grid-cols-3"
      >
        <Card v-for="feature in features" :key="feature.title">
          <CardHeader>
            <div class="flex size-10 items-center justify-center rounded-lg bg-primary/10">
              <Icon :name="feature.icon" class="size-5 text-primary" />
            </div>
            <CardTitle class="text-base">{{ feature.title }}</CardTitle>
          </CardHeader>
          <CardContent>
            <p class="text-sm text-muted-foreground">{{ feature.description }}</p>
          </CardContent>
        </Card>
      </div>
    </section>

    <!-- CTA -->
    <section class="border-t">
      <div
        v-motion
        :initial="{ opacity: 0 }"
        :enter="{ opacity: 1, transition: { duration: 500, delay: 400 } }"
        class="mx-auto max-w-5xl px-4 py-20 text-center space-y-4"
      >
        <h2 class="text-3xl font-bold">Ready to build the habit?</h2>
        <p class="text-muted-foreground">Join PillPal and take control of your health routine.</p>
        <Button size="lg" as-child>
          <NuxtLink to="/auth/sign-up">Create your account</NuxtLink>
        </Button>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
definePageMeta({ layout: false })

const features = [
  {
    icon: 'lucide:mail',
    title: 'Email reminders',
    description:
      'Get an email at the exact time you scheduled. One click to confirm you took your pill.',
  },
  {
    icon: 'lucide:calendar-check',
    title: 'Flexible schedule',
    description:
      'Set different pills, times, and days of the week. One schedule or many — your call.',
  },
  {
    icon: 'lucide:flame',
    title: 'Streak tracking',
    description:
      'See your consistency at a glance. Green means taken, red means missed. Keep the streak alive.',
  },
]
</script>
