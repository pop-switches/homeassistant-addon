ARG BUILD_FROM

# Everything below the final stage is a build stage. Nothing generated (OpenAPI
# spec, TypeScript SDK, built site) is committed; it is all produced here.
# Build stages are pinned to the build host's platform and cross-compile, so
# they run natively instead of under QEMU when building for armv7/i386.

# Build the server, and dump the OpenAPI spec from it
FROM --platform=$BUILDPLATFORM golang:1.26 AS server-build

ARG TARGETARCH
ARG TARGETVARIANT

WORKDIR /src/server

COPY server/go.mod server/go.sum ./
RUN go mod download

COPY server/ ./

RUN mkdir /out && go run . get-openapi > /out/openapi.json
RUN CGO_ENABLED=0 GOOS=linux GOARCH=$TARGETARCH GOARM=${TARGETVARIANT#v} \
    go build -o /out/server .

# Generate the TypeScript client for the site from the spec.
# Keep the version and flags in sync with generate-server-sdk in the Makefile.
FROM --platform=$BUILDPLATFORM eclipse-temurin:21-jre AS sdk-build

ADD --checksum=sha256:5790e99b92fb0d3c423aebe524222fbb7b835e7088bafcc4f241f93f73845b00 \
    https://repo1.maven.org/maven2/org/openapitools/openapi-generator-cli/7.28.0/openapi-generator-cli-7.28.0.jar \
    /openapi-generator-cli.jar

COPY --from=server-build /out/openapi.json /spec/openapi.json

RUN java -jar /openapi-generator-cli.jar generate \
    -i /spec/openapi.json \
    -g typescript \
    -o /out \
    --additional-properties="npmName=@smart-switches/server,npmVersion=0.0.0,paramNaming=original,modelPropertyNaming=original"

# Build the site. Keep the Node version in sync with site/.nvmrc.
FROM --platform=$BUILDPLATFORM node:20.19.5 AS site-build

WORKDIR /site

# src/api is an npm workspace, so it has to exist before npm ci runs
COPY site/package.json site/package-lock.json ./
COPY --from=sdk-build /out ./src/api
RUN npm ci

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
