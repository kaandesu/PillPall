<template>
  <div class="space-y-4">
    <div class="flex items-center justify-between">
      <h2 class="text-lg font-semibold">Pill history</h2>
      <Button variant="outline" size="sm" @click="reminder.fetchLogs()">
        <Icon name="lucide:refresh-cw" class="mr-2 size-4" />
        Refresh
      </Button>
    </div>

    <Tabs v-model="activeTab">
      <TabsList>
        <TabsTrigger value="all">All</TabsTrigger>
        <TabsTrigger value="taken">Taken</TabsTrigger>
        <TabsTrigger value="missed">Missed</TabsTrigger>
      </TabsList>

      <TabsContent value="all" class="mt-4">
        <div v-if="reminder.loading">
          <Skeleton
            v-for="i in 5"
            :key="i"
            class="h-12 w-full rounded-lg mb-2"
          />
        </div>
        <PillHistoryGrid v-else :logs="reminder.logs" />
      </TabsContent>

      <TabsContent value="taken" class="mt-4">
        <PillHistoryGrid :logs="takenLogs" />
      </TabsContent>

      <TabsContent value="missed" class="mt-4">
        <PillHistoryGrid :logs="missedLogs" />
      </TabsContent>
    </Tabs>
  </div>
</template>

<script setup lang="ts">
definePageMeta({ layout: "dashboard" });

const reminder = useReminderManager();
const activeTab = ref("all");

const takenLogs = computed(() =>
  reminder.logs.filter((l) => l.status === "taken"),
);
const missedLogs = computed(() =>
  reminder.logs.filter((l) => l.status === "missed"),
);

onMounted(() => {
  reminder.fetchLogs();
});
</script>
