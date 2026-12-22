# ---- Build stage ----
# Produce the static production bundle with Vite.
FROM node:22-alpine AS build
WORKDIR /app
COPY package*.json ./
RUN npm ci
COPY . .
# Same-origin API in the container: nginx proxies /api to the backend.
ENV VITE_API_URL=/api
RUN npm run build

# ---- Runtime stage ----
# Serve the bundle with nginx and reverse-proxy the API.
FROM nginx:1.27-alpine
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]
