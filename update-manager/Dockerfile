# Supplied by the Supervisor and by CI
ARG BUILD_ARCH

FROM golang:1.27.5 AS go

# Keep the Node version in sync with site/.nvmrc
FROM --platform=$BUILDPLATFORM node:20.20.2 AS site-build

WORKDIR /site
# src/api (the generated, committed API client) is an npm workspace that npm ci
# compiles with tsc, so it has to be there before npm ci runs.
COPY site/package.json site/package-lock.json ./
COPY site/src/api ./src/api
RUN npm ci
COPY site/ ./
RUN npm run build

FROM ghcr.io/home-assistant/${BUILD_ARCH}-base:3.21 AS homeassistant

COPY --from=go /usr/local/go /usr/local/go
ENV PATH "/usr/local/go/bin:$PATH"

RUN mkdir -p /update-manager/server

COPY ./server /update-manager/server

WORKDIR /update-manager/server
RUN go get ./...
RUN CG_ENABLED=0 go build -o server .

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
