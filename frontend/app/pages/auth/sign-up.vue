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
        <CardTitle>Create account</CardTitle>
        <CardDescription
          >Fill in the details below to get started.</CardDescription
        >
      </CardHeader>
      <CardContent>
        <form class="space-y-4" @submit="onSubmit">
          <FormField v-slot="{ componentField }" name="name">
            <FormItem>
              <FormLabel>Name</FormLabel>
              <FormControl>
                <Input placeholder="Your name" v-bind="componentField" />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>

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

          <FormField v-slot="{ componentField }" name="phone">
            <FormItem>
              <FormLabel>
                Phone
                <span class="text-muted-foreground text-xs ml-1"
                  >(optional)</span
                >
              </FormLabel>
              <FormControl>
                <Input
                  type="tel"
                  placeholder="+1 555 000 0000"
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
            <span v-if="isSubmitting || auth.loading">Creating account…</span>
            <span v-else>Create account</span>
          </Button>
        </form>
      </CardContent>
      <CardFooter class="justify-center text-sm text-muted-foreground">
        Already have an account?
        <NuxtLink to="/auth/sign-in" class="ml-1 underline">Sign in</NuxtLink>
      </CardFooter>
    </Card>
  </div>
</template>

<script setup lang="ts">
import { toTypedSchema } from "@vee-validate/zod";
import { useForm } from "vee-validate";
import { z } from "zod";
import { useAuthManager } from "~/stores/auth-manager";

definePageMeta({ layout: false });

const auth = useAuthManager();

const schema = toTypedSchema(
  z.object({
    name: z.string().min(2, "Name must be at least 2 characters"),
    email: z.string().email(),
    phone: z.string().optional(),
    password: z.string().min(8, "Password must be at least 8 characters"),
  }),
);

const { handleSubmit, isSubmitting } = useForm({ validationSchema: schema });

const onSubmit = handleSubmit((values) => {
  auth.signUp({
    name: values.name,
    email: values.email,
    phone: values.phone,
    password: values.password,
    onSuccess: () => navigateTo("/dashboard"),
  });
});
</script>
