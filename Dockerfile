FROM node:24-alpine AS frontend
WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY frontend ./
RUN npm run build

FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY --from=frontend /src/internal/web/dist ./internal/web/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /out/ ./cmd/... \
  && mkdir /out/data

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build --chown=nonroot:nonroot /out/data /data
COPY --from=build /out/quorumkv-server /out/quorumkvctl /out/quorumkv-console /usr/local/bin/
VOLUME /data
EXPOSE 8090
ENTRYPOINT ["/usr/local/bin/quorumkv-console"]
CMD ["lab", "--dir", "/data", "--listen", "0.0.0.0:8090"]
