# Pretend outside services: the email provider (05) and the LLM API (09). Not your code.
# One image runs both (compose picks mailer.ts or llm.ts).
FROM node:24-alpine AS deps
WORKDIR /mocks
COPY package.json ./
RUN npm install --omit=dev --no-audit --no-fund

# Same first two layers as the TypeScript shop's image, so Docker stores them once.
FROM alpine:3.23
RUN apk add --no-cache nodejs
WORKDIR /mocks
COPY package.json ./
COPY --from=deps /mocks/node_modules ./node_modules
COPY *.ts ./
