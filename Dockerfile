FROM golang:1.27.5-trixie@sha256:9e90ede802d84ae4c908cea5ebd9751386bd5c925d94e51c45b38844341e4e50 AS builder

ENV GOTOOLCHAIN=local GOOS=linux GOARCH=amd64 CGO_ENABLED=1
RUN go install golang.org/x/vuln/cmd/govulncheck@v1.8.0 \
    && git config --system --add safe.directory /src
WORKDIR /src

FROM builder AS build
COPY . .
ARG REVISION=unknown
ARG SOURCE_DATE_EPOCH=0
RUN ./utils/headless/build.sh

FROM builder AS probe
COPY . .
RUN go build -mod=readonly -tags=container,netgo,osusergo,sqlite_omit_load_extension \
    -trimpath -buildvcs=false -ldflags '-s -w' \
    -o headless-dist/runtime-probe ./utils/headless/probe.go

FROM gcr.io/distroless/base-nossl-debian13:nonroot@sha256:a6d287ece9070d33e24682f426e24c95f3ee30ca5a5ffc0826d6be87aba0441b AS debian
FROM debian AS runtime

LABEL org.opencontainers.image.source="https://github.com/Enucatl/proton-bridge"

COPY --from=debian --chown=1000:1000 --chmod=0700 /home/nonroot /data
COPY --from=build --chmod=0755 /src/headless-dist/proton-bridge-headless /proton-bridge-headless
COPY --from=build /src/LICENSE /usr/share/doc/proton-bridge/LICENSE

ENV HOME=/data TMPDIR=/tmp
USER 1000:1000
WORKDIR /data
VOLUME ["/data"]
EXPOSE 1143/tcp 1025/tcp

HEALTHCHECK --interval=30s --timeout=15s --start-period=30s --retries=3 \
    CMD ["/proton-bridge-headless", "--healthcheck"]

ENTRYPOINT ["/proton-bridge-headless"]
CMD ["--noninteractive"]
