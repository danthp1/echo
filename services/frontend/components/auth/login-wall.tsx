'use client'

import { useState, useCallback } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { motion, AnimatePresence } from 'framer-motion'
import { springs } from '@/lib/springs'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogDescription,
} from '@/components/ui/dialog'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Separator } from '@/components/ui/separator'
import Link from 'next/link'

const loginWallSchema = z.object({
  email: z.string().email('Please enter a valid email address.'),
  password: z.string().min(6, 'Password must be at least 6 characters.'),
})

type LoginWallFormData = z.infer<typeof loginWallSchema>

// ── CR-07: LoginWallDialog defined at module scope ────────────────────────────
//
// Previously defined inside useLoginWall(), causing a new function reference on every
// parent render. React treats each new function reference as a new component type,
// unmounting and remounting the dialog (destroying hook state) on every state change.
// Moving to module scope gives it a stable identity, preserving useState/useForm state
// across re-renders.

interface LoginWallDialogProps {
  isOpen: boolean
  setIsOpen: (open: boolean) => void
  pendingCallback: (() => void) | null
  setPendingCallback: (cb: (() => void) | null) => void
  setIsAuthenticated: (v: boolean) => void
}

function LoginWallDialog({
  isOpen,
  setIsOpen,
  pendingCallback,
  setPendingCallback,
  setIsAuthenticated,
}: LoginWallDialogProps) {
  const [serverError, setServerError] = useState<string | null>(null)
  const [isPending, setIsPending] = useState(false)

  const {
    register,
    handleSubmit,
    formState: { errors },
    reset,
  } = useForm<LoginWallFormData>({
    resolver: zodResolver(loginWallSchema),
  })

  async function onSubmit(data: LoginWallFormData) {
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

      // Login succeeded — mark authenticated, close dialog, fire pending callback
      setIsAuthenticated(true)
      setIsOpen(false)
      reset()

      if (pendingCallback) {
        pendingCallback()
        setPendingCallback(null)
      }
    } catch {
      setServerError('Something went wrong. Please try again.')
    } finally {
      setIsPending(false)
    }
  }

  return (
    <Dialog open={isOpen} onOpenChange={setIsOpen}>
      <DialogContent className="sm:max-w-[400px]">
        <AnimatePresence>
          {isOpen && (
            <motion.div
              key="login-wall-content"
              initial={{ opacity: 0, scale: 0.95 }}
              animate={{ opacity: 1, scale: 1 }}
              exit={{ opacity: 0, scale: 0.95 }}
              transition={springs.modal}
            >
              <DialogHeader>
                <DialogTitle className="text-heading font-display text-center">
                  Sign in to continue
                </DialogTitle>
                <DialogDescription className="text-center">
                  You need to be signed in to perform this action.
                </DialogDescription>
              </DialogHeader>

              <form
                onSubmit={handleSubmit(onSubmit)}
                noValidate
                className="space-y-4 mt-4"
              >
                {/* Email */}
                <div className="space-y-1.5">
                  <Label htmlFor="wall-email" className="text-label uppercase tracking-wider">
                    Email
                  </Label>
                  <Input
                    id="wall-email"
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
                  <Label htmlFor="wall-password" className="text-label uppercase tracking-wider">
                    Password
                  </Label>
                  <Input
                    id="wall-password"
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

              <Separator className="my-4" />

              <p className="text-label text-center text-muted-foreground">
                Don&apos;t have an account?{' '}
                <Link
                  href="/register"
                  className="text-foreground underline underline-offset-2 hover:text-accent transition-colors"
                  onClick={() => setIsOpen(false)}
                >
                  Create one
                </Link>
              </p>
            </motion.div>
          )}
        </AnimatePresence>
      </DialogContent>
    </Dialog>
  )
}

// ── Hook ──────────────────────────────────────────────────────────────────────

/**
 * useLoginWall — hook that provides:
 * - `requireAuth(callback)`: calls callback if authenticated, otherwise opens the login wall dialog.
 * - `LoginWallDialog`: the login wall dialog component to render in the tree.
 *
 * Usage:
 * ```tsx
 * const { requireAuth, LoginWallDialog } = useLoginWall()
 * // ...
 * <button onClick={() => requireAuth(() => handleVote())}>Vote</button>
 * <LoginWallDialog />
 * ```
 */
export function useLoginWall() {
  const [isOpen, setIsOpen] = useState(false)
  const [pendingCallback, setPendingCallback] = useState<(() => void) | null>(null)
  const [isAuthenticated, setIsAuthenticated] = useState(false)

  const requireAuth = useCallback(
    (callback: () => void) => {
      if (isAuthenticated) {
        callback()
      } else {
        setPendingCallback(() => callback)
        setIsOpen(true)
      }
    },
    [isAuthenticated]
  )

  // Return a stable bound component by wrapping with the hook's state.
  // The component itself is at module scope (stable identity); props carry state.
  const BoundLoginWallDialog = useCallback(
    () => (
      <LoginWallDialog
        isOpen={isOpen}
        setIsOpen={setIsOpen}
        pendingCallback={pendingCallback}
        setPendingCallback={setPendingCallback}
        setIsAuthenticated={setIsAuthenticated}
      />
    ),
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [isOpen, pendingCallback]
  )

  return { requireAuth, LoginWallDialog: BoundLoginWallDialog }
}
