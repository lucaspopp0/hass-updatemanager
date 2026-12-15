# Supplied by the Supervisor and by CI
ARG BUILD_ARCH

# Build stages are pinned to the build host's platform, and the server
# cross-compiles, so building for another arch doesn't run Go under QEMU.
FROM --platform=$BUILDPLATFORM golang:1.27.5 AS server-build

ARG TARGETARCH
ARG TARGETVARIANT

WORKDIR /src/server

# Download layer: only the module files, so it stays cached until dependencies
# change.
COPY server/go.mod server/go.sum ./
RUN go mod download

# Build layer
COPY server/ ./
RUN CGO_ENABLED=0 GOOS=linux GOARCH=$TARGETARCH GOARM=${TARGETVARIANT#v} \
    go build -o /out/server .

# Keep the Node version in sync with site/.nvmrc
FROM --platform=$BUILDPLATFORM node:20.20.2 AS site-build

WORKDIR /site

# Install layer: only the manifests, so it stays cached until dependencies
# change. The generated API client (src/api) is an npm workspace, but it has no
# prepare script (make generate-server-sdk removes it), so npm ci doesn't compile
# it and its sources aren't needed yet.
COPY site/package.json site/package-lock.json ./
COPY site/src/api/package.json ./src/api/package.json
RUN npm ci

# Build layer
COPY site/ ./
RUN npm run build

FROM ghcr.io/home-assistant/${BUILD_ARCH}-base:3.21 AS homeassistant

COPY --from=server-build /out/server /update-manager/server/server
COPY --from=site-build /site/public /update-manager/site/public

COPY run.sh /
RUN chmod a+x /run.sh

# Persistent data directory
WORKDIR /data

# Expose port
EXPOSE 8000
CMD [ "/run.sh" ]

LABEL org.opencontainers.image.source=https://github.com/lucaspopp0/hass-update-manager
LABEL org.opencontainers.image.description="Add-on for home assistant"
LABEL org.opencontainers.image.licenses=MIT
