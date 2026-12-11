# Image du front : build Vite, puis Nginx non-root qui sert le site et relaie /api vers l'API.
FROM node:22.24.0-alpine3.24 AS build
WORKDIR /app
ENV HUSKY=0
COPY package.json package-lock.json ./
RUN npm ci --ignore-scripts
COPY index.html vite.config.ts tsconfig.json ./
COPY src ./src
# Le typage (tsc) est vérifié par la CI ; l'image ne fait que le bundle.
RUN npx --no-install vite build

FROM nginxinc/nginx-unprivileged:1.31.7-alpine3.24
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 8080
# Utilisateur non-root fourni par l'image nginx-unprivileged
USER 101
