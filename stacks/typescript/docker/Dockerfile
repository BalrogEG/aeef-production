# Build stage
FROM node:22-alpine AS builder
WORKDIR /app
COPY package*.json ./
RUN npm ci --production=false
COPY . .
RUN npm run build

# Production stage
FROM node:22-alpine AS runner
WORKDIR /app
RUN addgroup --system aeef && adduser --system --ingroup aeef app
COPY --from=builder --chown=app:aeef /app/.next/standalone ./
COPY --from=builder --chown=app:aeef /app/.next/static ./.next/static
COPY --from=builder --chown=app:aeef /app/public ./public
USER app
EXPOSE 3000
CMD ["node", "server.js"]
