<template>
  <div class="space-y-2">
    <div
      v-for="day in days"
      :key="day.dateStr"
      class="flex items-center gap-3 rounded-lg border p-3"
    >
      <div class="w-24 shrink-0 text-sm text-muted-foreground">
        {{ day.label }}
      </div>
      <div class="flex flex-wrap gap-2 flex-1">
        <template v-if="day.logs.length > 0">
          <div
            v-for="log in day.logs"
            :key="log.id"
            class="flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-medium text-white"
            :class="dotClass(log.status)"
            :title="pillNameFor(log)"
          >
            <Icon :name="dotIcon(log.status)" class="size-3" />
            <span>{{ pillNameFor(log) }}</span>
          </div>
        </template>
        <span v-else class="text-sm text-muted-foreground">—</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { ReminderLog } from '~/stores/reminder-manager'

const props = defineProps<{ logs: ReminderLog[] }>()

const days = computed(() => {
  const result = []
  const today = new Date()

  // Group logs by date
  const byDate = new Map<string, ReminderLog[]>()
  for (const log of props.logs) {
    const date = log.scheduled_at.split('T')[0]
    if (!byDate.has(date)) byDate.set(date, [])
    byDate.get(date)!.push(log)
  }

  for (let i = 0; i < 30; i++) {
    const d = new Date(today)
    d.setDate(d.getDate() - i)
    const dateStr = d.toISOString().split('T')[0]

    let label: string
    if (i === 0) label = 'Today'
    else if (i === 1) label = 'Yesterday'
    else label = d.toLocaleDateString([], { month: 'short', day: 'numeric' })

    result.push({
      dateStr,
      label,
      logs: byDate.get(dateStr) ?? [],
    })
  }

  return result
})

function pillNameFor(log: ReminderLog) {
  return log.expand?.reminder?.expand?.schedule?.pill_name ?? 'Pill'
}

function dotClass(status: string) {
  const map: Record<string, string> = {
    taken: 'bg-green-500',
    missed: 'bg-red-500',
    sent: 'bg-yellow-500',
    pending: 'bg-blue-400',
  }
  return map[status] ?? 'bg-gray-400'
}

function dotIcon(status: string) {
  const map: Record<string, string> = {
    taken: 'lucide:check',
    missed: 'lucide:x',
    sent: 'lucide:mail',
    pending: 'lucide:clock',
  }
  return map[status] ?? 'lucide:circle'
}
</script>
