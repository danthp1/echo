'use client'

import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { useState, Suspense } from 'react'
import { useRouter, useSearchParams } from 'next/navigation'
import Link from 'next/link'
import { motion } from 'framer-motion'
import { springs } from '@/lib/springs'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Separator } from '@/components/ui/separator'

const loginSchema = z.object({
  email: z.string().email('Please enter a valid email address.'),
  password: z.string().min(6, 'Password must be at least 6 characters.'),
})

type LoginFormData = z.infer<typeof loginSchema>

/**
 * Inner form component — uses useSearchParams (must be wrapped in Suspense).
 */
function LoginForm() {
  const router = useRouter()
  const searchParams = useSearchParams()
  const [serverError, setServerError] = useState<string | null>(null)
  const [isPending, setIsPending] = useState(false)

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<LoginFormData>({
    resolver: zodResolver(loginSchema),
  })

  async function onSubmit(data: LoginFormData) {
    setServerError(null)
    setIsPending(true)

    try {
      const res = await fetch('/api/auth/login', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(data),
      })

      const json = await res.json()

      if (!res.ok) {
        setServerError(json.error ?? 'Email or password is incorrect.')
        return
      }

      // T-09-05: Only redirect to relative paths (from param is validated server-side too)
      const rawFrom = searchParams.get('from')
      const redirectTo =
        rawFrom && rawFrom.startsWith('/') && !rawFrom.includes('://')
          ? decodeURIComponent(rawFrom)
          : '/'

      router.push(redirectTo)
      router.refresh()
    } catch {
      setServerError('Something went wrong. Please try again.')
    } finally {
      setIsPending(false)
    }
  }

  return (
    <form onSubmit={handleSubmit(onSubmit)} noValidate className="space-y-5">
      {/* Email */}
      <div className="space-y-1.5">
        <Label htmlFor="email" className="text-label uppercase tracking-wider">
          Email
        </Label>
        <Input
          id="email"
          type="email"
          autoComplete="email"
          placeholder="you@example.com"
          {...register('email')}
          aria-invalid={!!errors.email}
        />
        {errors.email && (
          <p className="text-label text-destructive">{errors.email.message}</p>
        )}
      </div>

      {/* Password */}
      <div className="space-y-1.5">
        <Label htmlFor="password" className="text-label uppercase tracking-wider">
          Password
        </Label>
        <Input
          id="password"
          type="password"
          autoComplete="current-password"
          placeholder="••••••••"
          {...register('password')}
          aria-invalid={!!errors.password}
        />
        {errors.password && (
          <p className="text-label text-destructive">{errors.password.message}</p>
        )}
      </div>

      {/* Server error */}
      {serverError && (
        <p className="text-label text-destructive text-center" role="alert">
          {serverError}
        </p>
      )}

      <Button
        type="submit"
        className="w-full"
        disabled={isPending}
        aria-busy={isPending}
      >
        {isPending ? 'Signing in…' : 'Sign In'}
      </Button>
    </form>
  )
}

export default function LoginPage() {
  return (
    <div className="min-h-screen bg-background flex flex-col items-center justify-center px-4">
      {/* Masthead */}
      <div className="text-center mb-8">
        <h1 className="text-display font-display text-foreground tracking-tight">
          The Daily Discourse
        </h1>
        <Separator className="my-4 max-w-[200px] mx-auto" />
        <p className="text-label text-muted-foreground uppercase tracking-widest">
          Member Sign In
        </p>
      </div>

      {/* Login card */}
      <motion.div
        initial={{ opacity: 0, scale: 0.95 }}
        animate={{ opacity: 1, scale: 1 }}
        transition={springs.modal}
        className="w-full max-w-[400px] bg-card border border-border rounded-[var(--radius-lg)] p-8 shadow-sm"
      >
        {/* Suspense is required because LoginForm uses useSearchParams */}
        <Suspense fallback={<div className="h-48" />}>
          <LoginForm />
        </Suspense>

        <Separator className="my-6" />

        <p className="text-label text-center text-muted-foreground">
          Don&apos;t have an account?{' '}
          <Link
            href="/register"
            className="text-foreground underline underline-offset-2 hover:text-accent transition-colors"
          >
            Create one
          </Link>
        </p>
      </motion.div>
    </div>
  )
}
