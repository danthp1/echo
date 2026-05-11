'use client'

import { useState, useRef, useCallback } from 'react'
import { Upload, X, ImageIcon } from 'lucide-react'
import { Progress } from '@/components/ui/progress'
import { cn } from '@/lib/utils'

const MAX_FILE_SIZE_BYTES = 10 * 1024 * 1024 // 10MB
const ACCEPTED_TYPES = ['image/jpeg', 'image/png', 'image/gif', 'image/webp']

interface ImageUploaderProps {
  /** Called with the image URL returned by MinIO after successful upload */
  onUploadComplete: (url: string) => void
  /** Called on upload error */
  onError?: (message: string) => void
  className?: string
}

/**
 * Drag-and-drop / click-to-upload image component.
 * Uploads to /api/images/upload (BFF proxy → MinIO).
 * Accepts: image/* (jpg, png, gif, webp), max 10MB.
 */
export function ImageUploader({
  onUploadComplete,
  onError,
  className,
}: ImageUploaderProps) {
  const [isDragging, setIsDragging] = useState(false)
  const [progress, setProgress] = useState<number | null>(null)
  const [previewUrl, setPreviewUrl] = useState<string | null>(null)
  const [uploadedUrl, setUploadedUrl] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)
  const fileInputRef = useRef<HTMLInputElement>(null)

  const handleFile = useCallback(
    async (file: File) => {
      // Client-side validation
      if (!ACCEPTED_TYPES.includes(file.type)) {
        const msg = 'Only JPEG, PNG, GIF, and WebP images are supported.'
        setError(msg)
        onError?.(msg)
        return
      }
      if (file.size > MAX_FILE_SIZE_BYTES) {
        const msg = 'Image must be 10MB or smaller.'
        setError(msg)
        onError?.(msg)
        return
      }

      setError(null)
      setProgress(0)

      // Show local preview
      const objectUrl = URL.createObjectURL(file)
      setPreviewUrl(objectUrl)

      try {
        const formData = new FormData()
        formData.append('image', file)

        // Use XMLHttpRequest for progress events
        const url = await new Promise<string>((resolve, reject) => {
          const xhr = new XMLHttpRequest()
          xhr.upload.addEventListener('progress', (e) => {
            if (e.lengthComputable) {
              setProgress(Math.round((e.loaded / e.total) * 100))
            }
          })
          xhr.addEventListener('load', () => {
            if (xhr.status >= 200 && xhr.status < 300) {
              try {
                const data = JSON.parse(xhr.responseText) as { url: string }
                resolve(data.url)
              } catch {
                reject(new Error('Invalid response from upload server'))
              }
            } else {
              reject(new Error(`Upload failed: ${xhr.status}`))
            }
          })
          xhr.addEventListener('error', () => reject(new Error('Upload failed')))
          xhr.open('POST', '/api/images/upload')
          xhr.send(formData)
        })

        setUploadedUrl(url)
        setProgress(100)
        onUploadComplete(url)
      } catch (err) {
        const msg = err instanceof Error ? err.message : 'Upload failed'
        setError(msg)
        onError?.(msg)
        setProgress(null)
        setPreviewUrl(null)
      }
    },
    [onUploadComplete, onError]
  )

  const handleDrop = useCallback(
    (e: React.DragEvent<HTMLDivElement>) => {
      e.preventDefault()
      setIsDragging(false)
      const file = e.dataTransfer.files[0]
      if (file) handleFile(file)
    },
    [handleFile]
  )

  const handleInputChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0]
    if (file) handleFile(file)
  }

  const handleClear = () => {
    setPreviewUrl(null)
    setUploadedUrl(null)
    setProgress(null)
    setError(null)
    if (fileInputRef.current) fileInputRef.current.value = ''
  }

  return (
    <div className={cn('space-y-3', className)}>
      {/* Drop zone */}
      {!uploadedUrl && (
        <div
          onClick={() => fileInputRef.current?.click()}
          onDragOver={(e) => {
            e.preventDefault()
            setIsDragging(true)
          }}
          onDragLeave={() => setIsDragging(false)}
          onDrop={handleDrop}
          role="button"
          tabIndex={0}
          aria-label="Upload image — click or drag and drop"
          onKeyDown={(e) => {
            if (e.key === 'Enter' || e.key === ' ') {
              e.preventDefault()
              fileInputRef.current?.click()
            }
          }}
          className={cn(
            'relative flex flex-col items-center justify-center gap-3 rounded-[var(--radius)] border-2 border-dashed cursor-pointer transition-colors min-h-[160px]',
            isDragging
              ? 'border-accent bg-accent/5'
              : 'border-border bg-muted/30 hover:bg-muted/60 hover:border-accent/50',
            'focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring'
          )}
        >
          {previewUrl ? (
            // eslint-disable-next-line @next/next/no-img-element
            <img
              src={previewUrl}
              alt="Upload preview"
              className="max-h-48 rounded-[var(--radius-sm)] object-contain"
            />
          ) : (
            <>
              <div className="flex items-center justify-center h-12 w-12 rounded-full bg-muted">
                {isDragging ? (
                  <ImageIcon className="h-6 w-6 text-accent" />
                ) : (
                  <Upload className="h-6 w-6 text-muted-foreground" />
                )}
              </div>
              <div className="text-center">
                <p className="text-label font-medium text-foreground">
                  {isDragging ? 'Drop to upload' : 'Click or drag an image here'}
                </p>
                <p className="text-label text-muted-foreground">
                  JPEG, PNG, GIF, WebP — max 10MB
                </p>
              </div>
            </>
          )}
        </div>
      )}

      {/* Hidden file input */}
      <input
        ref={fileInputRef}
        type="file"
        accept="image/*"
        className="sr-only"
        onChange={handleInputChange}
        aria-hidden="true"
      />

      {/* Upload progress */}
      {progress !== null && progress < 100 && (
        <div className="space-y-1">
          <div className="flex justify-between text-label text-muted-foreground">
            <span>Uploading…</span>
            <span>{progress}%</span>
          </div>
          <Progress value={progress} />
        </div>
      )}

      {/* Uploaded successfully */}
      {uploadedUrl && (
        <div className="relative">
          {/* eslint-disable-next-line @next/next/no-img-element */}
          <img
            src={previewUrl ?? uploadedUrl}
            alt="Uploaded image preview"
            className="w-full max-h-64 rounded-[var(--radius)] object-cover border border-border"
          />
          <button
            type="button"
            onClick={handleClear}
            aria-label="Remove image"
            className="absolute top-2 right-2 flex items-center justify-center h-7 w-7 rounded-full bg-background/90 border border-border hover:bg-destructive hover:text-destructive-foreground transition-colors"
          >
            <X className="h-4 w-4" aria-hidden="true" />
          </button>
        </div>
      )}

      {/* Error message */}
      {error && (
        <p role="alert" className="text-label text-destructive">
          {error}
        </p>
      )}
    </div>
  )
}
