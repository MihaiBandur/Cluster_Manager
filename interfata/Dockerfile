#frotend react lab 6
FROM node:24-alpine AS build

WORKDIR /app

COPY package.json package-lock.json ./
# npm ci instalează dependențele exact la versiunile din package-lock.json
RUN npm ci

COPY . .

ARG VITE_AUTH_URL=https://localhost:8082
ARG VITE_MANAGER_URL=https://localhost:8080
ARG VITE_STATUS_URL=https://localhost:8081
ENV VITE_AUTH_URL=$VITE_AUTH_URL \
    VITE_MANAGER_URL=$VITE_MANAGER_URL \
    VITE_STATUS_URL=$VITE_STATUS_URL

#comanda de build pentru interfata
RUN npm run build

FROM nginxinc/nginx-unprivileged:1.30-alpine

COPY nginx.conf /etc/nginx/conf.d/default.conf

COPY --from=build /app/dist /usr/share/nginx/html

EXPOSE 8443

#comanda care trimite in executie executabilul nostru
CMD ["nginx", "-g", "daemon off;"]