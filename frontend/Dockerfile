# 
FROM node:24-alpine as build-stage

WORKDIR /app

# ，
ENV NODE_OPTIONS="--max-old-space-size=4096"
ENV VITE_IS_DOCKER=true

# 
COPY package*.json ./
COPY packages/xlsx-0.20.2.tgz ./packages/xlsx-0.20.2.tgz

# 
RUN corepack enable
RUN pnpm install

# 
COPY . .

# 
RUN pnpm run build

# 
FROM nginx:stable-alpine as production-stage

# nginx
COPY --from=build-stage /app/dist /usr/share/nginx/html

# nginx
COPY nginx.conf /etc/nginx/templates/default.conf.template

# 
COPY docker-entrypoint.sh /docker-entrypoint.sh
RUN chmod +x /docker-entrypoint.sh

# （MB）
ENV MAX_FILE_SIZE_MB=50

# 
EXPOSE 80

ENTRYPOINT ["/docker-entrypoint.sh"] 