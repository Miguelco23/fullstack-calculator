FROM node:26.15.1-alpine3.25 AS frontend
WORKDIR /src
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

FROM golang:1.27.5-alpine3.25 AS backend
WORKDIR /src
COPY backend/ ./
RUN CGO_ENABLED=0 go build -trimpath -o /server .

# The binary is static and makes no outgoing connections, so it needs no base image.
FROM scratch
COPY --from=backend /server /server
COPY --from=frontend /src/dist /static
ENV STATIC_DIR=/static
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/server"]
