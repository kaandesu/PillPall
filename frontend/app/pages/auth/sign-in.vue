<template>
  <div class="flex min-h-screen items-center justify-center p-4">
    <Card class="w-full max-w-sm">
      <CardHeader>
        <div class="flex items-center gap-2 mb-2">
          <div
            class="flex size-8 items-center justify-center rounded-lg bg-primary text-primary-foreground"
          >
            <Icon name="lucide:pill" class="size-4" />
          </div>
          <span class="font-semibold text-lg">PillPal</span>
        </div>
        <CardTitle>Sign in</CardTitle>
        <CardDescription>Enter your credentials to continue.</CardDescription>
      </CardHeader>
      <CardContent>
        <form class="space-y-4" @submit="onSubmit">
          <FormField v-slot="{ componentField }" name="email">
            <FormItem>
              <FormLabel>Email</FormLabel>
              <FormControl>
                <Input
                  type="email"
                  placeholder="you@example.com"
                  v-bind="componentField"
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>

          <FormField v-slot="{ componentField }" name="password">
            <FormItem>
              <FormLabel>Password</FormLabel>
              <FormControl>
                <Input type="password" v-bind="componentField" />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>

          <Button
            type="submit"
            class="w-full"
            :disabled="isSubmitting || auth.loading"
          >
            <span v-if="isSubmitting || auth.loading">Signing in…</span>
            <span v-else>Sign in</span>
          </Button>
        </form>
      </CardContent>
      <CardFooter class="justify-center text-sm text-muted-foreground">
        No account?
        <NuxtLink to="/auth/sign-up" class="ml-1 underline">Sign up</NuxtLink>
      </CardFooter>
    </Card>
  </div>
</template>

<script setup lang="ts">
import { toTypedSchema } from "@vee-validate/zod";
import { useForm } from "vee-validate";
import { useAuthManager } from "~/stores/auth-manager";
import { z } from "zod";

definePageMeta({ layout: false });

const auth = useAuthManager();

const schema = toTypedSchema(
  z.object({
    email: z.string().email(),
    password: z.string().min(8),
  }),
);

const { handleSubmit, isSubmitting } = useForm({ validationSchema: schema });

const onSubmit = handleSubmit((values) => {
  auth.signIn({
    email: values.email,
    password: values.password,
    onSuccess: () => navigateTo("/dashboard"),
  });
});
</script>
