<template>
  <div
    v-motion
    :initial="{ opacity: 0, y: 12 }"
    :enter="{ opacity: 1, y: 0, transition: { duration: 300 } }"
  >
    <Card class="transition-shadow hover:shadow-md">
      <CardContent class="flex items-center justify-between p-4">
        <div class="flex items-center gap-3">
          <div
            class="flex size-10 items-center justify-center rounded-full"
            :class="statusBg"
          >
            <Icon :name="statusIcon" class="size-5 text-white" />
          </div>
          <div>
            <p class="font-semibold">{{ pillName }}</p>
            <p class="text-sm text-muted-foreground">{{ formattedTime }}</p>
          </div>
        </div>
        <div class="flex items-center gap-2">
          <Badge :variant="statusVariant">{{ statusLabel }}</Badge>
          <Button
            v-if="canMark"
            size="sm"
            @click="emit('mark', log.id, 'taken')"
          >
            Mark taken
          </Button>
        </div>
      </CardContent>
    </Card>
  </div>
</template>

<script setup lang="ts">
import type { ReminderLog } from '~/stores/reminder-manager'

const props = defineProps<{ log: ReminderLog }>()
const emit = defineEmits<{
  (e: 'mark', id: string, status: 'taken' | 'missed'): void
}>()

const pillName = computed(
  () => props.log.expand?.reminder?.expand?.schedule?.pill_name ?? 'Pill reminder'
)

const formattedTime = computed(() => {
  const d = new Date(props.log.scheduled_at)
  return d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
})

const canMark = computed(
  () => props.log.status === 'sent' || props.log.status === 'pending'
)

const statusBg = computed(() => {
  const map: Record<string, string> = {
    taken: 'bg-green-500',
    missed: 'bg-red-500',
    sent: 'bg-yellow-500',
    pending: 'bg-blue-400',
  }
  return map[props.log.status] ?? 'bg-gray-400'
})

const statusIcon = computed(() => {
  const map: Record<string, string> = {
    taken: 'lucide:check',
    missed: 'lucide:x',
    sent: 'lucide:mail',
    pending: 'lucide:clock',
  }
  return map[props.log.status] ?? 'lucide:circle'
})

const statusLabel = computed(() => {
  const map: Record<string, string> = {
    taken: 'Taken',
    missed: 'Missed',
    sent: 'Reminder sent',
    pending: 'Pending',
  }
  return map[props.log.status] ?? props.log.status
})

const statusVariant = computed((): 'default' | 'secondary' | 'destructive' | 'outline' => {
  const map: Record<string, 'default' | 'secondary' | 'destructive' | 'outline'> = {
    taken: 'default',
    missed: 'destructive',
    sent: 'secondary',
    pending: 'outline',
  }
  return map[props.log.status] ?? 'outline'
})
</script>
