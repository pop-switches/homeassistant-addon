ARG BUILD_FROM

# The site is built here instead of being committed. Build stages are pinned to
# the build host's platform, and the server cross-compiles, so building for
# another arch doesn't run Node or Go under QEMU.

FROM --platform=$BUILDPLATFORM golang:1.26 AS server-build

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
FROM --platform=$BUILDPLATFORM node:20.19.5 AS site-build

WORKDIR /site

# Install layer: only the manifests, so it stays cached until dependencies
# change. src/api (the generated API client) is an npm workspace whose prepare
# script compiles it with tsc, which npm ci runs even with --ignore-scripts. The
# site imports the client's TypeScript directly and never uses that output, so
# drop the script here instead of copying in the sources it would compile.
# COPY site/ below puts the original package.json back.
COPY site/package.json site/package-lock.json ./
COPY site/src/api/package.json ./src/api/package.json
RUN npm pkg delete scripts.prepare --workspace=src/api \
    && npm ci

# Build layer
COPY site/ ./
RUN npm run build

FROM $BUILD_FROM AS homeassistant

COPY --from=server-build /out/server /smartswitches/server/server
COPY --from=site-build /site/public /smartswitches/site/public

COPY run.sh /
RUN chmod a+x /run.sh

# Persistent data directory
WORKDIR /data

# Expose port
EXPOSE 8000
CMD [ "/run.sh" ]

LABEL org.opencontainers.image.source=https://github.com/pop-switches/homeassistant-addon
LABEL org.opencontainers.image.description="Add-on for home assistant"
LABEL org.opencontainers.image.licenses=MIT
