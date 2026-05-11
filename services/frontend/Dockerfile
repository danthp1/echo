# ─── Build stage ──────────────────────────────────────────────────────────────
# Uses context: . (project root) per docker-compose.yml build.context
# This allows COPY from the monorepo root if needed.
FROM node:22-alpine AS builder
WORKDIR /app

# Copy dependency manifests first — maximises Docker layer cache
COPY services/frontend/package.json services/frontend/package-lock.json ./
RUN npm ci

# Copy frontend source after deps (cache invalidates only on source change)
COPY services/frontend/ .

# Build Next.js with output: standalone (configured in next.config.ts)
RUN npm run build

# ─── Runtime stage ────────────────────────────────────────────────────────────
FROM node:22-alpine AS runner
WORKDIR /app

ENV NODE_ENV=production
ENV PORT=3000
ENV HOSTNAME="0.0.0.0"

# Copy the standalone bundle (includes server.js + minimal node_modules)
COPY --from=builder /app/.next/standalone ./

# Copy static assets — NOT included in standalone bundle automatically (Pitfall 1)
COPY --from=builder /app/.next/static ./.next/static

# Copy public directory — also not bundled automatically
COPY --from=builder /app/public ./public

EXPOSE 3000

# Use node directly — 'next start' does not work with output: standalone
CMD ["node", "server.js"]
