FROM node:22-alpine AS build
WORKDIR /app
ARG API_INTERNAL_URL=http://api:8080
ENV API_INTERNAL_URL=$API_INTERNAL_URL
ARG USE_PREBUILT_WEB=false
COPY package.json package-lock.json ./
COPY . .
RUN --mount=type=cache,target=/root/.npm if [ "$USE_PREBUILT_WEB" = "true" ]; then \
      test -f .next/standalone/server.js; \
    else \
      npm ci --prefer-offline --fetch-retries=8 --no-audit --no-fund && npm run build; \
    fi
FROM node:22-alpine
WORKDIR /app
ENV NODE_ENV=production
COPY --from=build /app/.next/standalone ./
COPY --from=build /app/.next/static ./.next/static
COPY --from=build /app/public ./public
EXPOSE 3000
CMD ["node", "server.js"]
