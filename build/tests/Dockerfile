# The runner of the Go tests in Linux (ADR 0086): Go and the module's packages, so this computer's
# antivirus sees none of the files, the renames and the loopback connections a run makes.
# cmd/dockertest builds it from the files copied below and streams the working tree into each run;
# nothing of the repository is mounted. It is built again when one of those files changes.

FROM golang:1.27.5-trixie

# purego: Wails needs it, or cgo, on Linux (docs/linux-port.md).
ENV CGO_ENABLED=0 GOFLAGS=-tags=purego GOTOOLCHAIN=local

WORKDIR /repo
COPY go.mod go.sum ./
RUN go mod download
