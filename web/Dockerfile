FROM node:20-alpine AS builder

WORKDIR /app

# Proto files needed for build
COPY proto/ ../proto/

# Web app
COPY web/package.json web/yarn.lock ./
RUN yarn install --frozen-lockfile

COPY web/ .

# Generated files should already exist from proto-gen
COPY web/gen/ ./gen/

RUN yarn build

FROM node:20-alpine AS runner

WORKDIR /app

ENV NODE_ENV=production

COPY --from=builder /app/package.json ./
COPY --from=builder /app/yarn.lock ./
COPY --from=builder /app/.next ./.next
COPY --from=builder /app/node_modules ./node_modules
COPY --from=builder /app/public ./public 2>/dev/null || true

EXPOSE 3000

CMD ["yarn", "start"]
