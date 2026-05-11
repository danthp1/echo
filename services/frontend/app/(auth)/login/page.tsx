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
import { Logo } from '@/components/ui/logo'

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
    <div className="min-h-screen flex flex-col items-center justify-center px-4">
      <motion.div
        initial={{ opacity: 0, scale: 0.95 }}
        animate={{ opacity: 1, scale: 1 }}
        transition={springs.modal}
        className="w-full max-w-md bg-card border border-border rounded-[var(--radius)] p-8 md:p-12 shadow-[0px_10px_30px_rgba(0,51,255,0.04)]"
      >
        {/* Logo + brand header */}
        <div className="text-center mb-8">
          <Logo className="h-12 w-auto mx-auto mb-4 text-primary" />
          <h1 className="text-headline font-display text-primary mb-1">Editorial Echo</h1>
          <p className="text-label-caps text-muted-foreground uppercase tracking-widest">
            Soft Precision News
          </p>
        </div>

        <Separator className="mb-8" />

        {/* Form — Suspense required for useSearchParams */}
        <Suspense fallback={<div className="h-48" />}>
          <LoginForm />
        </Suspense>

        <Separator className="my-6" />

        <p className="text-label-caps text-center text-muted-foreground">
          Don&apos;t have an account?{' '}
          <Link href="/register" className="text-primary hover:underline font-medium">
            Create Account
          </Link>
        </p>
      </motion.div>
    </div>
  )
}
