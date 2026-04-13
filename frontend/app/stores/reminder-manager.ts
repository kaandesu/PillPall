import { defineStore } from "pinia";
import { useAuthManager } from "./auth-manager";
export type Reminder = {
  id: string;
  schedule: string;
  days_of_week: string[];
  reminder_time: string;
  is_active: boolean;
  created: string;
};

export type ReminderLog = {
  id: string;
  reminder: string;
  user: string;
  scheduled_at: string;
  status: "pending" | "sent" | "taken" | "missed";
  notification_type: string;
  response_token: string;
  responded_at: string;
  expand?: {
    reminder?: Reminder & {
      expand?: {
        schedule?: {
          id: string;
          pill_name: string;
          notes: string;
          is_active: boolean;
        };
      };
    };
  };
};

export const useReminderManager = defineStore("ReminderManager", () => {
  const auth = useAuthManager();
  const config = useRuntimeConfig();
  const pb = usePocketBase();

  const reminders = ref<Reminder[]>([]);
  const logs = ref<ReminderLog[]>([]);
  const loading = ref(false);

  // ─── Reminders CRUD ───────────────────────────────────────────────────────

  const fetchReminders = async (scheduleId: string) => {
    const res = await auth.API(() =>
      $fetch<{ data: Reminder[] }>("/api/reminders", {
        baseURL: config.public.apiUrl as string,
        headers: { Authorization: `Bearer ${auth.token}` },
        query: { schedule_id: scheduleId },
      }),
    );
    reminders.value = res?.data ?? [];
  };

  const createReminder = async (payload: Partial<Reminder>) => {
    const res = await auth.API(() =>
      $fetch<{ data: Reminder }>("/api/reminders", {
        method: "POST",
        baseURL: config.public.apiUrl as string,
        headers: { Authorization: `Bearer ${auth.token}` },
        body: payload,
      }),
    );
    if (res?.data) reminders.value.push(res.data);
    return res?.data;
  };

  const updateReminder = async (id: string, payload: Partial<Reminder>) => {
    const res = await auth.API(() =>
      $fetch<{ data: Reminder }>(`/api/reminders/${id}`, {
        method: "PUT",
        baseURL: config.public.apiUrl as string,
        headers: { Authorization: `Bearer ${auth.token}` },
        body: payload,
      }),
    );
    if (res?.data) {
      const idx = reminders.value.findIndex((r) => r.id === id);
      if (idx !== -1) reminders.value[idx] = res.data;
    }
    return res?.data;
  };

  const deleteReminder = async (id: string) => {
    await auth.API(() =>
      $fetch(`/api/reminders/${id}`, {
        method: "DELETE",
        baseURL: config.public.apiUrl as string,
        headers: { Authorization: `Bearer ${auth.token}` },
      }),
    );
    reminders.value = reminders.value.filter((r) => r.id !== id);
  };

  // ─── Logs ─────────────────────────────────────────────────────────────────

  const fetchLogs = async () => {
    if (!auth.userAccount?.id) return;
    loading.value = true;
    try {
      const records = await pb.collection("reminder_logs").getFullList({
        sort: "-scheduled_at",
        expand: "reminder,reminder.schedule",
        filter: `user = "${auth.userAccount.id}"`,
      });
      logs.value = records as unknown as ReminderLog[];
    } catch (e) {
      createToast({ message: "Failed to load history", type: "error" })();
    } finally {
      loading.value = false;
    }
  };

  const markLog = async (id: string, status: "taken" | "missed") => {
    await auth.API(() =>
      $fetch(`/api/reminder-logs/${id}/mark`, {
        method: "PATCH",
        baseURL: config.public.apiUrl as string,
        headers: { Authorization: `Bearer ${auth.token}` },
        body: { status },
      }),
    );
    // Optimistically update local state
    const log = logs.value.find((l) => l.id === id);
    if (log) {
      log.status = status;
      log.responded_at = new Date().toISOString();
    }
    createToast({
      message: status === "taken" ? "Marked as taken!" : "Marked as missed",
      type: status === "taken" ? "success" : "info",
    })();
  };

  // ─── Computed ─────────────────────────────────────────────────────────────

  const todayLogs = computed(() => {
    const today = new Date().toISOString().split("T")[0];
    return logs.value.filter((l) => l.scheduled_at.startsWith(today));
  });

  const streak = computed(() => {
    if (logs.value.length === 0) return 0;

    // Group logs by date
    const byDate = new Map<string, ReminderLog[]>();
    for (const log of logs.value) {
      const date = log.scheduled_at.split("T")[0];
      if (!byDate.has(date)) byDate.set(date, []);
      byDate.get(date)!.push(log);
    }

    let count = 0;
    const today = new Date();

    for (let i = 0; i < 365; i++) {
      const d = new Date(today);
      d.setDate(d.getDate() - i);
      const dateStr = d.toISOString().split("T")[0];

      const dayLogs = byDate.get(dateStr);
      if (!dayLogs || dayLogs.length === 0) {
        // Skip today if no logs yet (streak not broken)
        if (i === 0) continue;
        break;
      }

      // All logs for this day must be "taken" to count toward streak
      const allTaken = dayLogs.every((l) => l.status === "taken");
      if (!allTaken) break;

      count++;
    }

    return count;
  });

  return {
    reminders,
    logs,
    loading,
    todayLogs,
    streak,
    fetchReminders,
    createReminder,
    updateReminder,
    deleteReminder,
    fetchLogs,
    markLog,
  };
});
