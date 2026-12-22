FROM golang:1.27-alpine AS go
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd cmd
COPY internal internal
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /server ./cmd/server
RUN GOOS=js GOARCH=wasm go build -ldflags="-s -w" -o /wasm/sim.wasm ./cmd/wasm && cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" /wasm/

FROM node:22-alpine AS client
WORKDIR /src
COPY client/package.json client/package-lock.json ./
RUN npm ci
COPY client .
COPY --from=go /wasm/ public/
RUN npm run bundle

FROM scratch
COPY --from=go /server /server
COPY --from=client /src/dist /client
ENV CLIENT_DIR=/client PORT=8080
USER 65534
ENTRYPOINT ["/server"]
