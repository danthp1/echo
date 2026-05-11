'use client'

import { useState } from 'react'
import { useRouter } from 'next/navigation'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { motion } from 'framer-motion'
import Link from 'next/link'
import { ChevronRight } from 'lucide-react'
import { Tabs, TabsList, TabsTrigger, TabsContent } from '@/components/ui/tabs'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { ImageUploader } from '@/components/media/image-uploader'
import { apiPost } from '@/lib/api'
import { springs } from '@/lib/springs'
import {
  ToastProvider,
  ToastViewport,
  Toast,
  ToastTitle,
  ToastDescription,
  ToastClose,
} from '@/components/ui/toast'

// ── Zod schemas per post type ───────────────────────────────────────────────

const textPostSchema = z.object({
  title: z.string().min(1, 'Title is required').max(300, 'Title must be 300 characters or fewer'),
  body: z.string().optional(),
})

const linkPostSchema = z.object({
  title: z.string().min(1, 'Title is required').max(300, 'Title must be 300 characters or fewer'),
  url: z.string().url('Must be a valid URL'),
})

const imagePostSchema = z.object({
  title: z.string().min(1, 'Title is required').max(300, 'Title must be 300 characters or fewer'),
  image_url: z.string().url('Image must be uploaded first').optional(),
})

type TextPostFormData = z.infer<typeof textPostSchema>
type LinkPostFormData = z.infer<typeof linkPostSchema>
type ImagePostFormData = z.infer<typeof imagePostSchema>

interface PageProps {
  params: Promise<{ community: string }>
}

export default function SubmitPage({ params }: PageProps) {
  // Next.js 15+ async params — use React.use() or handle in a sync way
  // For client components we extract from URL
  const [community, setCommunity] = useState<string>('')
  const router = useRouter()

  // Extract community from URL path since we can't use async params in 'use client'
  if (!community && typeof window !== 'undefined') {
    const match = window.location.pathname.match(/\/r\/([^/]+)\/submit/)
    if (match?.[1]) {
      setCommunity(match[1])
    }
  }

  const [postType, setPostType] = useState<'text' | 'link' | 'image'>('text')
  const [uploadedImageUrl, setUploadedImageUrl] = useState<string | null>(null)
  const [submitError, setSubmitError] = useState<string | null>(null)
  const [isSubmitting, setIsSubmitting] = useState(false)
  const [toastOpen, setToastOpen] = useState(false)
  const [toastMessage, setToastMessage] = useState('')

  const textForm = useForm<TextPostFormData>({
    resolver: zodResolver(textPostSchema),
    defaultValues: { title: '', body: '' },
  })

  const linkForm = useForm<LinkPostFormData>({
    resolver: zodResolver(linkPostSchema),
    defaultValues: { title: '', url: '' },
  })

  const imageForm = useForm<ImagePostFormData>({
    resolver: zodResolver(imagePostSchema),
    defaultValues: { title: '' },
  })

  const showErrorToast = (msg: string) => {
    setToastMessage(msg)
    setToastOpen(true)
  }

  const handleTextSubmit = async (data: TextPostFormData) => {
    setIsSubmitting(true)
    setSubmitError(null)
    try {
      const post = await apiPost<{ id: string }>('/posts', {
        community_id: community,
        type: 'text',
        title: data.title,
        body: data.body ?? '',
      })
      router.push(`/r/${community}/comments/${post.id}`)
    } catch {
      const msg = "Couldn't publish your post. Check your connection and try again."
      setSubmitError(msg)
      showErrorToast(msg)
    } finally {
      setIsSubmitting(false)
    }
  }

  const handleLinkSubmit = async (data: LinkPostFormData) => {
    setIsSubmitting(true)
    setSubmitError(null)
    try {
      const post = await apiPost<{ id: string }>('/posts', {
        community_id: community,
        type: 'link',
        title: data.title,
        url: data.url,
      })
      router.push(`/r/${community}/comments/${post.id}`)
    } catch {
      const msg = "Couldn't publish your post. Check your connection and try again."
      setSubmitError(msg)
      showErrorToast(msg)
    } finally {
      setIsSubmitting(false)
    }
  }

  const handleImageSubmit = async (data: ImagePostFormData) => {
    if (!uploadedImageUrl) {
      imageForm.setError('image_url', { message: 'Please upload an image first' })
      return
    }
    setIsSubmitting(true)
    setSubmitError(null)
    try {
      const post = await apiPost<{ id: string }>('/posts', {
        community_id: community,
        type: 'image',
        title: data.title,
        image_url: uploadedImageUrl,
      })
      router.push(`/r/${community}/comments/${post.id}`)
    } catch {
      const msg = "Couldn't publish your post. Check your connection and try again."
      setSubmitError(msg)
      showErrorToast(msg)
    } finally {
      setIsSubmitting(false)
    }
  }

  const communityDisplay = community || '[community]'

  return (
    <ToastProvider>
      <main className="min-h-screen py-[var(--space-2xl)]">
        <div className="max-w-[var(--content-width)] mx-auto px-[var(--space-md)]">
          {/* Breadcrumb */}
          <nav
            aria-label="Breadcrumb"
            className="flex items-center gap-1 text-label text-muted-foreground mb-[var(--space-lg)]"
          >
            <Link
              href={`/r/${communityDisplay}`}
              className="hover:text-foreground transition-colors"
            >
              r/{communityDisplay}
            </Link>
            <ChevronRight className="h-3 w-3" aria-hidden="true" />
            <span className="text-foreground">Submit</span>
          </nav>

          {/* Page heading */}
          <h1 className="text-heading font-display font-bold text-foreground mb-[var(--space-xl)]">
            Create a Post
          </h1>

          {/* Form card */}
          <motion.div
            initial={{ opacity: 0, y: 16 }}
            animate={{ opacity: 1, y: 0 }}
            transition={springs.page}
            className="bg-card border border-border rounded-[var(--radius)] p-[var(--space-xl)]"
          >
            <Tabs
              value={postType}
              onValueChange={(v) => setPostType(v as 'text' | 'link' | 'image')}
            >
              <TabsList className="mb-[var(--space-xl)] w-full bg-transparent border border-border h-10 p-0 gap-0">
                <TabsTrigger
                  value="text"
                  className="flex-1 h-10 rounded-none border-b-2 border-transparent data-[state=active]:border-accent data-[state=active]:text-accent data-[state=active]:bg-transparent data-[state=active]:shadow-none"
                >
                  Text
                </TabsTrigger>
                <TabsTrigger
                  value="link"
                  className="flex-1 h-10 rounded-none border-b-2 border-transparent data-[state=active]:border-accent data-[state=active]:text-accent data-[state=active]:bg-transparent data-[state=active]:shadow-none"
                >
                  Link
                </TabsTrigger>
                <TabsTrigger
                  value="image"
                  className="flex-1 h-10 rounded-none border-b-2 border-transparent data-[state=active]:border-accent data-[state=active]:text-accent data-[state=active]:bg-transparent data-[state=active]:shadow-none"
                >
                  Image
                </TabsTrigger>
              </TabsList>

              {/* Text post */}
              <TabsContent value="text">
                <form
                  onSubmit={textForm.handleSubmit(handleTextSubmit)}
                  noValidate
                  className="space-y-[var(--space-lg)]"
                >
                  <div className="space-y-2">
                    <Label htmlFor="text-title">Title</Label>
                    <Input
                      id="text-title"
                      {...textForm.register('title')}
                      placeholder="Post title"
                      className="text-heading font-display"
                      maxLength={300}
                      aria-describedby={
                        textForm.formState.errors.title ? 'text-title-error' : undefined
                      }
                    />
                    {textForm.formState.errors.title && (
                      <p id="text-title-error" role="alert" className="text-label text-destructive">
                        {textForm.formState.errors.title.message}
                      </p>
                    )}
                  </div>

                  <div className="space-y-2">
                    <Label htmlFor="text-body">Body (optional)</Label>
                    <Textarea
                      id="text-body"
                      {...textForm.register('body')}
                      placeholder="Write your post (markdown supported)…"
                      className="min-h-[200px] resize-y"
                    />
                  </div>

                  {submitError && (
                    <p role="alert" className="text-label text-destructive">
                      {submitError}
                    </p>
                  )}

                  <Button
                    type="submit"
                    disabled={isSubmitting}
                    className="w-full sm:w-auto"
                  >
                    {isSubmitting ? 'Publishing…' : 'Publish Post'}
                  </Button>
                </form>
              </TabsContent>

              {/* Link post */}
              <TabsContent value="link">
                <form
                  onSubmit={linkForm.handleSubmit(handleLinkSubmit)}
                  noValidate
                  className="space-y-[var(--space-lg)]"
                >
                  <div className="space-y-2">
                    <Label htmlFor="link-title">Title</Label>
                    <Input
                      id="link-title"
                      {...linkForm.register('title')}
                      placeholder="Post title"
                      className="text-heading font-display"
                      maxLength={300}
                      aria-describedby={
                        linkForm.formState.errors.title ? 'link-title-error' : undefined
                      }
                    />
                    {linkForm.formState.errors.title && (
                      <p id="link-title-error" role="alert" className="text-label text-destructive">
                        {linkForm.formState.errors.title.message}
                      </p>
                    )}
                  </div>

                  <div className="space-y-2">
                    <Label htmlFor="link-url">URL</Label>
                    <Input
                      id="link-url"
                      type="url"
                      {...linkForm.register('url')}
                      placeholder="https://example.com"
                      aria-describedby={
                        linkForm.formState.errors.url ? 'link-url-error' : undefined
                      }
                    />
                    {linkForm.formState.errors.url && (
                      <p id="link-url-error" role="alert" className="text-label text-destructive">
                        {linkForm.formState.errors.url.message}
                      </p>
                    )}
                  </div>

                  {submitError && (
                    <p role="alert" className="text-label text-destructive">
                      {submitError}
                    </p>
                  )}

                  <Button
                    type="submit"
                    disabled={isSubmitting}
                    className="w-full sm:w-auto"
                  >
                    {isSubmitting ? 'Publishing…' : 'Publish Post'}
                  </Button>
                </form>
              </TabsContent>

              {/* Image post */}
              <TabsContent value="image">
                <form
                  onSubmit={imageForm.handleSubmit(handleImageSubmit)}
                  noValidate
                  className="space-y-[var(--space-lg)]"
                >
                  <div className="space-y-2">
                    <Label htmlFor="image-title">Title</Label>
                    <Input
                      id="image-title"
                      {...imageForm.register('title')}
                      placeholder="Post title"
                      className="text-heading font-display"
                      maxLength={300}
                      aria-describedby={
                        imageForm.formState.errors.title ? 'image-title-error' : undefined
                      }
                    />
                    {imageForm.formState.errors.title && (
                      <p id="image-title-error" role="alert" className="text-label text-destructive">
                        {imageForm.formState.errors.title.message}
                      </p>
                    )}
                  </div>

                  <div className="space-y-2">
                    <Label>Image</Label>
                    <ImageUploader
                      onUploadComplete={(url) => {
                        setUploadedImageUrl(url)
                        imageForm.clearErrors('image_url')
                      }}
                      onError={() => {
                        setUploadedImageUrl(null)
                      }}
                    />
                    {imageForm.formState.errors.image_url && (
                      <p role="alert" className="text-label text-destructive">
                        {imageForm.formState.errors.image_url.message}
                      </p>
                    )}
                  </div>

                  {submitError && (
                    <p role="alert" className="text-label text-destructive">
                      {submitError}
                    </p>
                  )}

                  <Button
                    type="submit"
                    disabled={isSubmitting || !uploadedImageUrl}
                    className="w-full sm:w-auto"
                  >
                    {isSubmitting ? 'Publishing…' : 'Publish Post'}
                  </Button>
                </form>
              </TabsContent>
            </Tabs>
          </motion.div>
        </div>
      </main>

      {/* Toast notifications */}
      <ToastViewport />
      <Toast
        open={toastOpen}
        onOpenChange={setToastOpen}
        variant="destructive"
        duration={5000}
      >
        <div>
          <ToastTitle>Post not published</ToastTitle>
          <ToastDescription>{toastMessage}</ToastDescription>
        </div>
        <ToastClose />
      </Toast>
    </ToastProvider>
  )
}
