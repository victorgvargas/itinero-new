FROM node:20-alpine AS builder

WORKDIR /build

COPY package.json package-lock.json* ./
RUN npm install

COPY . .
RUN npm run build 2>&1 && ls -la dist/ || (echo "Build failed or dist not found" && ls -la)

FROM node:20-alpine

WORKDIR /app

RUN npm install -g http-server

COPY --from=builder /build/dist ./

EXPOSE 3000

CMD ["http-server", ".", "-p", "3000", "-c-1", "--spa"]
