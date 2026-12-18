FROM node:22-alpine AS build
WORKDIR /app
ARG NPM_REGISTRY=https://registry.npmjs.org
COPY package.json pnpm-lock.yaml ./
RUN set -eu; \
    PNPM_VER=$(node -p "require('./package.json').packageManager.split('@')[1].split('+')[0]"); \
    REG="${NPM_REGISTRY%/}"; \
    if ! npm install -g "pnpm@${PNPM_VER}" --registry="${REG}" --fetch-retries=2 --fetch-retry-mintimeout=2000 --fetch-retry-maxtimeout=5000 --fetch-timeout=20000; then \
      if [ "${REG}" = "https://registry.npmjs.org" ]; then \
        echo "Primary npm registry unreachable; falling back to https://registry.npmmirror.com"; \
        REG="https://registry.npmmirror.com"; \
        npm install -g "pnpm@${PNPM_VER}" --registry="${REG}" --fetch-retries=3 --fetch-timeout=30000; \
      else \
        exit 1; \
      fi; \
    fi; \
    pnpm config set manage-package-manager-versions false; \
    pnpm config set registry "${REG}"; \
    pnpm config set fetch-retries 5; \
    pnpm config set fetch-retry-mintimeout 5000; \
    pnpm config set fetch-retry-maxtimeout 60000; \
    pnpm config set fetch-timeout 60000; \
    if ! pnpm install --frozen-lockfile; then \
      if [ "${REG}" = "https://registry.npmjs.org" ]; then \
        echo "Primary npm registry failed during pnpm install; retrying with https://registry.npmmirror.com"; \
        pnpm config set registry "https://registry.npmmirror.com"; \
        pnpm install --frozen-lockfile; \
      else \
        exit 1; \
      fi; \
    fi
COPY . .
RUN pnpm build

FROM nginx:1.29-alpine
COPY --from=build /app/dist /usr/share/nginx/html
COPY --chmod=0755 docker-entrypoint.d/30-hanichi-webfonts.sh /docker-entrypoint.d/
