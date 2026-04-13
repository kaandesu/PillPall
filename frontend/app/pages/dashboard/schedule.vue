<template>
  <div class="space-y-4">
    <!-- Header row -->
    <div class="flex items-center justify-between">
      <div>
        <h2 class="text-lg font-semibold">My schedules</h2>
        <p class="text-sm text-muted-foreground">Manage your pill reminders.</p>
      </div>
      <Dialog v-model:open="showForm">
        <DialogTrigger as-child>
          <Button @click="editId = undefined">
            <Icon name="lucide:plus" class="mr-2 size-4" />
            New schedule
          </Button>
        </DialogTrigger>
        <DialogContent class="max-w-lg max-h-[90vh] overflow-y-auto">
          <DialogHeader>
            <DialogTitle>{{
              editId ? "Edit schedule" : "New schedule"
            }}</DialogTitle>
            <DialogDescription>
              {{
                editId
                  ? "Update this pill schedule."
                  : "Set up a new pill reminder schedule."
              }}
            </DialogDescription>
          </DialogHeader>
          <ScheduleForm
            :schedule-id="editId"
            @saved="onSaved"
            @cancel="showForm = false"
          />
        </DialogContent>
      </Dialog>
    </div>

    <!-- Schedule list -->
    <div v-if="schedules.loading" class="space-y-3">
      <Skeleton v-for="i in 3" :key="i" class="h-24 w-full rounded-lg" />
    </div>

    <div
      v-else-if="schedules.schedules.length === 0"
      class="rounded-lg border border-dashed p-10 text-center"
    >
      <Icon
        name="lucide:calendar-plus"
        class="mx-auto size-10 text-muted-foreground mb-2"
      />
      <p class="text-sm text-muted-foreground">
        No schedules yet. Create your first one.
      </p>
    </div>

    <div v-else class="space-y-3">
      <div
        v-for="schedule in schedules.schedules"
        :key="schedule.id"
        v-motion
        :initial="{ opacity: 0, x: -10 }"
        :enter="{ opacity: 1, x: 0, transition: { duration: 300 } }"
      >
        <Card>
          <CardContent class="flex items-center justify-between p-4">
            <div class="flex items-center gap-3">
              <div
                class="flex size-10 items-center justify-center rounded-full bg-primary/10"
              >
                <Icon name="lucide:pill" class="size-5 text-primary" />
              </div>
              <div>
                <p class="font-semibold">{{ schedule.pill_name }}</p>
                <p v-if="schedule.notes" class="text-sm text-muted-foreground">
                  {{ schedule.notes }}
                </p>
              </div>
            </div>
            <div class="flex items-center gap-2">
              <Badge :variant="schedule.is_active ? 'default' : 'secondary'">
                {{ schedule.is_active ? "Active" : "Paused" }}
              </Badge>
              <Switch
                :checked="schedule.is_active"
                @update:checked="(v) => schedules.toggleActive(schedule.id, v)"
              />
              <Button
                variant="ghost"
                size="icon"
                @click="openEdit(schedule.id)"
              >
                <Icon name="lucide:pencil" class="size-4" />
              </Button>
              <AlertDialog>
                <AlertDialogTrigger as-child>
                  <Button variant="ghost" size="icon">
                    <Icon
                      name="lucide:trash-2"
                      class="size-4 text-destructive"
                    />
                  </Button>
                </AlertDialogTrigger>
                <AlertDialogContent>
                  <AlertDialogHeader>
                    <AlertDialogTitle>Delete schedule?</AlertDialogTitle>
                    <AlertDialogDescription>
                      This will delete "{{ schedule.pill_name }}" and all its
                      reminders. This cannot be undone.
                    </AlertDialogDescription>
                  </AlertDialogHeader>
                  <AlertDialogFooter>
                    <AlertDialogCancel>Cancel</AlertDialogCancel>
                    <AlertDialogAction
                      class="bg-destructive text-destructive-foreground hover:bg-destructive/90"
                      @click="schedules.deleteSchedule(schedule.id)"
                    >
                      Delete
                    </AlertDialogAction>
                  </AlertDialogFooter>
                </AlertDialogContent>
              </AlertDialog>
            </div>
          </CardContent>
        </Card>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
definePageMeta({ layout: "dashboard" });

const schedules = useScheduleManager();
const showForm = ref(false);
const editId = ref<string | undefined>(undefined);

onMounted(() => {
  schedules.fetchSchedules();
});

function openEdit(id: string) {
  editId.value = id;
  showForm.value = true;
}

function onSaved() {
  showForm.value = false;
  schedules.fetchSchedules();
}
</script>
