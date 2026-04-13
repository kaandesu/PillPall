<template>
  <Sidebar>
    <SidebarHeader class="p-4">
      <div class="flex items-center gap-2">
        <div class="flex size-8 items-center justify-center rounded-lg bg-primary text-primary-foreground">
          <Icon name="lucide:pill" class="size-4" />
        </div>
        <span class="font-semibold">PillPal</span>
      </div>
    </SidebarHeader>

    <SidebarContent>
      <SidebarGroup>
        <SidebarGroupLabel>Navigation</SidebarGroupLabel>
        <SidebarGroupContent>
          <SidebarMenu>
            <SidebarMenuItem v-for="item in navItems" :key="item.href">
              <SidebarMenuButton as-child :is-active="route.path === item.href">
                <NuxtLink :to="item.href">
                  <Icon :name="item.icon" class="size-4" />
                  <span>{{ item.label }}</span>
                </NuxtLink>
              </SidebarMenuButton>
            </SidebarMenuItem>
          </SidebarMenu>
        </SidebarGroupContent>
      </SidebarGroup>
    </SidebarContent>

    <SidebarFooter class="p-4 space-y-2">
      <div v-if="auth.userAccount" class="px-2 py-1">
        <p class="text-xs font-medium truncate">{{ auth.userAccount.name || 'User' }}</p>
        <p class="text-xs text-muted-foreground truncate">{{ auth.userAccount.email }}</p>
      </div>
      <Button variant="ghost" class="w-full justify-start gap-2" @click="auth.logout()">
        <Icon name="lucide:log-out" class="size-4" />
        Sign out
      </Button>
    </SidebarFooter>
  </Sidebar>
</template>

<script setup lang="ts">
const route = useRoute()
const auth = useAuthManager()

const navItems = [
  { href: '/dashboard', label: 'Today', icon: 'lucide:home' },
  { href: '/dashboard/schedule', label: 'Schedule', icon: 'lucide:calendar' },
  { href: '/dashboard/history', label: 'History', icon: 'lucide:history' },
]
</script>
