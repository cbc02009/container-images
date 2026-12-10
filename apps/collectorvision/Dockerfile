# syntax=docker/dockerfile:1

# CollectorVision web scanner (https://github.com/HanClinto/CollectorVision).
# Upstream publishes no container image: its Pages workflow checks out the
# repo, unpacks a release-hosted model/catalog bundle over
# examples/web_scanner, stamps a build ID into the sources and serves the
# result statically. This image performs the same deploy step at build time.
# Upstream tags no source releases (its GitHub releases carry only the asset
# bundles), so the source commit is pinned by hand -- bump
# COLLECTORVISION_COMMIT, COLLECTORVISION_BUNDLE_SHA256 and the VERSION in
# docker-bake.hcl together when a new scanner build is wanted.

ARG VERSION=1.0.0
ARG COLLECTORVISION_COMMIT=5b562f4ec62fed6938891c4f2209426ff5a07c0a
ARG COLLECTORVISION_BUNDLE_TAG=web-scanner-assets
ARG COLLECTORVISION_BUNDLE_SHA256=6138910aedad5108c40bd0f2afffaef216326474594b53c128ad4e9cc158eb97

# renovate: datasource=docker depName=alpine
ARG COLLECTORVISION_BUILD_IMAGE=alpine:3.23@sha256:469c9ea410b9215eaee7976ba6c0639039b444be8e5d638f7abbada189971eb2
# renovate: datasource=docker depName=nginxinc/nginx-unprivileged
ARG COLLECTORVISION_RUNTIME_IMAGE=nginxinc/nginx-unprivileged:1.31.7-alpine3.24@sha256:b5047b9b76845eac124358373c6852377c52e4b05834a47647e955dd91cb8f1e

FROM ${COLLECTORVISION_BUILD_IMAGE} AS site

ARG COLLECTORVISION_COMMIT
ARG COLLECTORVISION_BUNDLE_TAG
ARG COLLECTORVISION_BUNDLE_SHA256

# curl for the fetches, GNU tar + zstd for the release bundle (-tar.zst).
RUN apk add --no-cache curl tar zstd

WORKDIR /src
RUN curl -fsSL "https://codeload.github.com/HanClinto/CollectorVision/tar.gz/${COLLECTORVISION_COMMIT}" \
      | tar -xz --strip-components=1

# The bundle carries the ONNX models, the v1 catalog and the vendored ONNX
# Runtime Web files -- the parts the repo ignores and only publishes as a
# release asset. Extracted in place, exactly as upstream's Pages workflow does.
RUN curl -fsSL -o /tmp/bundle.tar.zst \
      "https://github.com/HanClinto/CollectorVision/releases/download/${COLLECTORVISION_BUNDLE_TAG}/web-scanner-assets.tar.zst" \
 && printf '%s  %s\n' "${COLLECTORVISION_BUNDLE_SHA256}" /tmp/bundle.tar.zst | sha256sum -c - \
 && tar --zstd -xf /tmp/bundle.tar.zst -C examples/web_scanner \
 && rm -f /tmp/bundle.tar.zst

# Upstream stamps the short SHA into the __BUILD_ID__ placeholders (the
# service worker and the ?v= query strings rely on it to avoid mixing a stale
# cached module with a new deployment) and fails the build if one survives.
RUN BUILD_ID="$(printf '%.7s' "${COLLECTORVISION_COMMIT}")" \
 && sed -i "s/__BUILD_ID__/${BUILD_ID}/g" \
      examples/web_scanner/*.html examples/web_scanner/*.js \
      examples/web_scanner/*.mjs examples/web_scanner/*.json \
 && ! grep -q '__BUILD_ID__' \
      examples/web_scanner/*.html examples/web_scanner/*.js \
      examples/web_scanner/*.mjs examples/web_scanner/*.json

FROM ${COLLECTORVISION_RUNTIME_IMAGE}

COPY nginx.conf /etc/nginx/conf.d/default.conf

# index.html, app.js, the workers and the applet all resolve their assets
# relatively, so serving the bundle root as the document root is enough.
COPY --from=site /src/examples/web_scanner/ /usr/share/nginx/html/

EXPOSE 8080
