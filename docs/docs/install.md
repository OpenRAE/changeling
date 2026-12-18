# Install

Install the `changeling` binary from a release archive or from source.
To run Changeling, you also need Go 1.26 or later, because Changeling runs `go test`.

## Pre-compiled binaries

Each [release](https://github.com/OpenRAE/changeling/releases/latest) has archives for these systems:

| System | Architectures |
| --- | --- |
| Linux | `386`, `amd64`, `arm64` |
| macOS | `amd64`, `arm64` |
| Windows | `386`, `amd64`, `arm64` |

All archives are `.tar.gz` files. A release also has a `checksums.txt` file with the SHA-256 of each archive.

1. Download the archive for your system and the `checksums.txt` file of the same release.
    The archive name is `changeling_<version>_<os>_<arch>.tar.gz`.

2. Check the archive. For example, on Linux:

    ```shell
    sha256sum --check --ignore-missing checksums.txt
    ```

    The command prints `OK` for the archive. If it does not, download the archive again.

3. Extract the archive:

    ```shell
    tar -xzf changeling_<version>_linux_amd64.tar.gz
    ```

4. Copy the `changeling` binary to a directory in your `PATH`. For example:

    ```shell
    sudo cp changeling /usr/local/bin
    ```

## From source

### Go install

You need the [Go toolchain](https://go.dev/dl/), 1.26 or later.

```shell
go install github.com/OpenRAE/changeling/cmd/changeling@v<version>
```

The `go` command puts the binary in `$(go env GOPATH)/bin`, or in `GOBIN` if it is set.

### Build

You need the [Go toolchain](https://go.dev/dl/), Git, and `make`.

```shell
git clone https://github.com/OpenRAE/changeling.git
cd changeling
make build
```

The binary is `dist/bin/changeling`.

## Check the installation

Run this command:

```shell
changeling --version
```

The output gives the version, the operating system, and the architecture. For example:

```text
changeling version 0.10.0 linux/amd64
```
