<template>
  <form class="space-y-5" @submit="onSubmit">
    <!-- Schedule fields -->
    <FormField v-slot="{ componentField }" name="pill_name">
      <FormItem>
        <FormLabel>Pill name</FormLabel>
        <FormControl>
          <Input placeholder="e.g. Vitamin D3" v-bind="componentField" />
        </FormControl>
        <FormMessage />
      </FormItem>
    </FormField>

    <FormField v-slot="{ componentField }" name="notes">
      <FormItem>
        <FormLabel>Notes <span class="text-muted-foreground text-xs">(optional)</span></FormLabel>
        <FormControl>
          <Input placeholder="e.g. Take with food" v-bind="componentField" />
        </FormControl>
        <FormMessage />
      </FormItem>
    </FormField>

    <!-- Reminder time slots -->
    <div class="space-y-3">
      <div class="flex items-center justify-between">
        <Label>Reminder times</Label>
        <Button type="button" variant="outline" size="sm" @click="addSlot">
          <Icon name="lucide:plus" class="size-4 mr-1" />
          Add time
        </Button>
      </div>

      <div v-for="(slot, idx) in slots" :key="idx" class="rounded-lg border p-3 space-y-3">
        <div class="flex items-center justify-between">
          <span class="text-sm font-medium">Time {{ idx + 1 }}</span>
          <Button
            v-if="slots.length > 1"
            type="button"
            variant="ghost"
            size="sm"
            @click="removeSlot(idx)"
          >
            <Icon name="lucide:trash-2" class="size-4 text-destructive" />
          </Button>
        </div>

        <!-- Time input -->
        <div>
          <Label class="text-xs text-muted-foreground mb-1 block">Time</Label>
          <Input type="time" v-model="slot.time" required />
        </div>

        <!-- Days checkboxes -->
        <div>
          <Label class="text-xs text-muted-foreground mb-2 block">Days</Label>
          <div class="flex flex-wrap gap-2">
            <label
              v-for="day in dayOptions"
              :key="day.value"
              class="flex items-center gap-1.5 cursor-pointer"
            >
              <Checkbox
                :checked="slot.days.includes(day.value)"
                @update:checked="(v) => toggleDay(idx, day.value, v)"
              />
              <span class="text-sm">{{ day.label }}</span>
            </label>
          </div>
        </div>
      </div>
    </div>

    <div class="flex justify-end gap-2 pt-2">
      <Button type="button" variant="outline" @click="emit('cancel')">Cancel</Button>
      <Button type="submit" :disabled="isSubmitting || saving">
        <span v-if="isSubmitting || saving">Saving…</span>
        <span v-else>{{ scheduleId ? 'Save changes' : 'Create schedule' }}</span>
      </Button>
    </div>
  </form>
</template>

<script setup lang="ts">
import { toTypedSchema } from '@vee-validate/zod'
import { useForm } from 'vee-validate'
import { z } from 'zod'

const props = defineProps<{
  scheduleId?: string
}>()

const emit = defineEmits<{
  (e: 'saved'): void
  (e: 'cancel'): void
}>()

const scheduleManager = useScheduleManager()
const reminderManager = useReminderManager()
const saving = ref(false)

const dayOptions = [
  { value: 'mon', label: 'Mon' },
  { value: 'tue', label: 'Tue' },
  { value: 'wed', label: 'Wed' },
  { value: 'thu', label: 'Thu' },
  { value: 'fri', label: 'Fri' },
  { value: 'sat', label: 'Sat' },
  { value: 'sun', label: 'Sun' },
]

// Reminder slots managed separately from VeeValidate
const slots = ref<{ days: string[]; time: string }[]>([
  { days: ['mon', 'tue', 'wed', 'thu', 'fri'], time: '09:00' },
])

function addSlot() {
  slots.value.push({ days: ['mon', 'tue', 'wed', 'thu', 'fri'], time: '09:00' })
}

function removeSlot(idx: number) {
  slots.value.splice(idx, 1)
}

function toggleDay(slotIdx: number, day: string, checked: boolean) {
  const slot = slots.value[slotIdx]
  if (checked) {
    if (!slot.days.includes(day)) slot.days.push(day)
  } else {
    slot.days = slot.days.filter((d) => d !== day)
  }
}

const schema = toTypedSchema(
  z.object({
    pill_name: z.string().min(1, 'Pill name is required'),
    notes: z.string().optional(),
  })
)

const { handleSubmit, isSubmitting } = useForm({ validationSchema: schema })

const onSubmit = handleSubmit(async (values) => {
  saving.value = true
  try {
    if (props.scheduleId) {
      // Edit mode: only update schedule fields
      await scheduleManager.updateSchedule(props.scheduleId, {
        pill_name: values.pill_name,
        notes: values.notes ?? '',
      })
    } else {
      // Create mode: create schedule then each reminder slot
      const schedule = await scheduleManager.createSchedule({
        pill_name: values.pill_name,
        notes: values.notes ?? '',
        is_active: true,
      })
      if (schedule?.id) {
        for (const slot of slots.value) {
          if (slot.days.length === 0 || !slot.time) continue
          await reminderManager.createReminder({
            schedule: schedule.id,
            days_of_week: slot.days,
            reminder_time: slot.time,
            is_active: true,
          })
        }
      }
    }
    createToast({ message: props.scheduleId ? 'Schedule updated' : 'Schedule created!', type: 'success' })()
    emit('saved')
  } catch {
    createToast({ message: 'Failed to save schedule', type: 'error' })()
  } finally {
    saving.value = false
  }
})
</script>
