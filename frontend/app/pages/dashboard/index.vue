<template>
  <div class="space-y-6">
    <!-- Streak banner -->
    <div
      v-motion
      :initial="{ opacity: 0, y: -10 }"
      :enter="{ opacity: 1, y: 0, transition: { duration: 400 } }"
      class="rounded-xl border bg-gradient-to-r from-primary/10 to-primary/5 p-6 flex items-center gap-4"
    >
      <div
        class="flex size-14 items-center justify-center rounded-full bg-primary text-primary-foreground text-2xl font-bold"
      >
        {{ reminder.streak }}
      </div>
      <div>
        <p class="text-2xl font-bold">
          {{ reminder.streak }} day{{ reminder.streak !== 1 ? "s" : "" }}
        </p>
        <p class="text-sm text-muted-foreground">
          Current streak — keep it going!
        </p>
      </div>
      <div class="ml-auto">
        <Icon name="lucide:flame" class="size-8 text-orange-400" />
      </div>
    </div>

    <!-- Today's pills -->
    <div>
      <h2 class="text-base font-semibold mb-3">Today's pills</h2>
      <div v-if="reminder.loading" class="space-y-3">
        <Skeleton v-for="i in 3" :key="i" class="h-16 w-full rounded-lg" />
      </div>
      <div
        v-else-if="reminder.todayLogs.length === 0"
        class="rounded-lg border border-dashed p-8 text-center"
      >
        <Icon
          name="lucide:check-circle"
          class="mx-auto size-10 text-muted-foreground mb-2"
        />
        <p class="text-sm text-muted-foreground">
          No pills scheduled for today.
        </p>
        <Button variant="link" as-child class="mt-1">
          <NuxtLink to="/dashboard/schedule">Create a schedule</NuxtLink>
        </Button>
      </div>
      <div v-else class="space-y-3">
        <TodayPillCard
          v-for="log in reminder.todayLogs"
          :key="log.id"
          :log="log"
          @mark="(id, status) => reminder.markLog(id, status)"
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
definePageMeta({ layout: "dashboard" });

const reminder = useReminderManager();

onMounted(() => {
  reminder.fetchLogs();
});
</script>
