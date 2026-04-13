export type Schedule = {
  id: string
  user: string
  pill_name: string
  notes: string
  is_active: boolean
  created: string
  updated: string
}

export const useScheduleManager = defineStore('ScheduleManager', () => {
  const auth = useAuthManager()
  const config = useRuntimeConfig()

  const schedules = ref<Schedule[]>([])
  const loading = ref(false)

  const fetchSchedules = async () => {
    loading.value = true
    try {
      const res = await auth.API(() =>
        $fetch<{ data: Schedule[] }>('/api/schedules', {
          baseURL: config.public.apiUrl as string,
          headers: { Authorization: `Bearer ${auth.token}` },
        })
      )
      schedules.value = res?.data ?? []
    } catch {
      createToast({ message: 'Failed to load schedules', type: 'error' })()
    } finally {
      loading.value = false
    }
  }

  const createSchedule = async (payload: Partial<Schedule>) => {
    const res = await auth.API(() =>
      $fetch<{ data: Schedule }>('/api/schedules', {
        method: 'POST',
        baseURL: config.public.apiUrl as string,
        headers: { Authorization: `Bearer ${auth.token}` },
        body: payload,
      })
    )
    if (res?.data) schedules.value.push(res.data)
    return res?.data
  }

  const updateSchedule = async (id: string, payload: Partial<Schedule>) => {
    const res = await auth.API(() =>
      $fetch<{ data: Schedule }>(`/api/schedules/${id}`, {
        method: 'PUT',
        baseURL: config.public.apiUrl as string,
        headers: { Authorization: `Bearer ${auth.token}` },
        body: payload,
      })
    )
    if (res?.data) {
      const idx = schedules.value.findIndex((s) => s.id === id)
      if (idx !== -1) schedules.value[idx] = res.data
    }
    return res?.data
  }

  const deleteSchedule = async (id: string) => {
    await auth.API(() =>
      $fetch(`/api/schedules/${id}`, {
        method: 'DELETE',
        baseURL: config.public.apiUrl as string,
        headers: { Authorization: `Bearer ${auth.token}` },
      })
    )
    schedules.value = schedules.value.filter((s) => s.id !== id)
  }

  const toggleActive = async (id: string, isActive: boolean) => {
    return updateSchedule(id, { is_active: isActive })
  }

  return {
    schedules,
    loading,
    fetchSchedules,
    createSchedule,
    updateSchedule,
    deleteSchedule,
    toggleActive,
  }
})
