target "docker-metadata-action" {}

variable "APP" {
  default = "collectorvision"
}

variable "VERSION" {
  // Upstream publishes no source releases (only the model/catalog asset
  // bundles), so there is no version to track with Renovate: the scanner
  // source is pinned by commit in the Dockerfile and this image version is
  // ours to bump alongside it.
  default = "1.0.0"
}

variable "SOURCE" {
  default = "https://github.com/HanClinto/CollectorVision"
}

group "default" {
  targets = ["image-local"]
}

target "image" {
  inherits = ["docker-metadata-action"]
  args = {
    VERSION = "${VERSION}"
  }
  labels = {
    "org.opencontainers.image.source" = "${SOURCE}"
  }
}

target "image-local" {
  inherits = ["image"]
  output = ["type=docker"]
  tags = ["${APP}:${VERSION}"]
}

target "image-all" {
  inherits = ["image"]
  platforms = [
    "linux/amd64"
  ]
}
