# vimto

![vimto logo](logo.png "vimto: virtual machine testing orchestrator")

`vimto` is a virtual machine testing orchestrator for the Go toolchain. It
allows you to easily run Go unit tests using a specific Linux kernel.

The tests are executed inside an ephemeral VM, with an [execution
environment](docs/environment.md) which mimics the host.

It's possible to obtain the kernel from an OCI image like the ones maintained at
[`cilium/ci-kernels`](https://github.com/cilium/ci-kernels):
```shell
vimto -kernel ghcr.io/cilium/ci-kernels:stable -- go test .
```

Or, from a single binary:
```shell
vimto -kernel /path/to/vmlinuz -- go test .
```

Finally, you can also use a path to a directory if you need to load kernel
modules inside the guest:
```shell
vimto -kernel /path/to/dir -- go test .
```

> Note: `vimto` expects the kernel to be at `/boot/vmlinuz` for containers and
  directories. See also [Container format](docs/container.md).

Most of vimto's CLI flags can also be kept in a [`.vimto.toml`](#configuration)
at the root of a Git repository for ease of use:
```shell
vimto -- go test .
```

## Installation

Install using the Go toolchain:

```shell
CGO_ENABLED=0 go install github.com/go-vimto/vimto@latest
```

### GitHub Actions

In GitHub Actions workflows, use the action directly to install `vimto` and
QEMU:

```yaml
- uses: go-vimto/vimto@v0.5.0
  # Optional inputs:
  with:
    # Override the vimto release to install (e.g. v0.5.0 or latest).
    # Defaults to the action ref.
    version: v0.5.0
    # Set to false to skip installing QEMU and configuring /dev/kvm.
    qemu_install: true
    # Comma-separated guest architecture(s) to install QEMU for (amd64, arm64).
    # Defaults to the runner architecture.
    qemu_arch: amd64,arm64
```

The action installs the release binary (both vX.Y tags and SHA pins are
supported), installs QEMU for the runner's architecture and configures
`/dev/kvm` permissions if present.

## Configuration

`vimto` reads a configuration file `.vimto.toml` in [TOML] format, either from the current directory or from the root of the git repository enclosing the current directory.

All available options and their values are in [testdata/default.toml](./testdata/default.toml).

Relative paths in the configuration file are resolved against the directory
containing it.

## Cross-architecture tests

`vimto` honours the `GOARCH` environment variable and boots a guest of a matching
architecture, using emulation if necessary:

```shell
GOARCH=arm64 vimto -kernel ghcr.io/cilium/ci-kernels:stable -userland alpine -- go test .
```

This requires the appropriate `qemu-system-*` binary on the host and uses TCG
instead of KVM, which is significantly slower. The host's binaries can't be
executed by a foreign-architecture guest, so `-userland` is required.

## Userland

By default, the guest uses the host's root filesystem. Use `-userland` to use an
OCI image or a local directory as the guest's root instead:

```shell
vimto -kernel vmlinuz -userland alpine -- go test .
```

## Directory Sharing

`vimto` maps the current Git repository as well as the working directory of the
calling process into the guest automatically:

```
sd-9p-0 on /home/timo/vimto type 9p (<opts>)
sd-9p-1 on /home/timo/vimto/docs type 9p (<opts>)
```

Additional host directories can be shared with the guest using Docker-style
mappings:

```shell
vimto -kernel vmlinuz -volume /host/path:/guest/path -- go test .
```

Or in `.vimto.toml`:

```toml
volumes = [{ host = "/host/path", guest = "/guest/path" }]
```

If the guest path is omitted, the host path is mapped into the guest verbatim.
Paths containing a colon are not supported.

Directories are mounted in the guest in a fixed order. A later mount hides
whatever an earlier one put at the same location:

1. The guest's root: the host's root or the `-userland`, with the kernel image
   merged over it.
1. The Git repository and the working directory.
1. When running `go test`, the directory containing the test binary (typically a
   subdir of `/tmp`)
1. Volumes from `.vimto.toml`, followed by `-volume` flags, in the order given.

Keep the following in mind:

- Two or more different host directories cannot be mounted at the same guest
  path.
- Specify nested mounts in the correct order so they don't shadow each other.
- Volumes can be mounted into the repository or the working directory in the
  guest. Take care not to shadow them by accident.
- Symlinks are followed by the guest kernel when the directory is mounted, so
  the result depends on the layout of the guest's root and of the volumes
  mounted before it.

## Currently not supported

* Networking
* Interactive shell sessions

## Requirements

* An `amd64` or `arm64` host running Linux
* A recent version of `qemu` (8.1.3 is known to work)
* A Linux kernel with the necessary configuration (>= 4.9 is known to work)
* KVM (optional, see [VIMTO_DISABLE_KVM](docs/tips.md))

Here is a non-exhaustive list of required Linux options:

* `CONFIG_9P_FS=y`
* `CONFIG_DEVTMPFS=y`
* `CONFIG_NET_9P_VIRTIO=y`
* `CONFIG_NET_9P=y`
* `CONFIG_NET_CORE=y`
* `CONFIG_OVERLAY_FS=y`
* `CONFIG_PCI=y`
* `CONFIG_SYSFS=y`
* `CONFIG_TMPFS=y`
* `CONFIG_TTY=y`
* `CONFIG_UNIX=y`
* `CONFIG_UNIX98_PTYS=y`
* `CONFIG_VIRTIO_CONSOLE=y`
* `CONFIG_VIRTIO_MMIO=y`
* `CONFIG_VIRTIO_NET=y`
* `CONFIG_VIRTIO_PCI=y`
* `CONFIG_VIRTIO=y`
* `CONFIG_VT=y`

[TOML]: https://toml.io/en/v1.0.0
