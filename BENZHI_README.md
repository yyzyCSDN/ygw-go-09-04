# Container verification

The image uses the official Go 1.23 base, retains the Go toolchain, downloads
dependencies during build, and switches runtime module access to `GOPROXY=off`
and `GOSUMDB=off` after the project builds.

```sh
docker build -f benzhi.Dockerfile -t ygw-go-09-04:benzhi .
docker run --rm ygw-go-09-04:benzhi go test ./...
```

The build script defaults to amd64. Set `TARGET_PLATFORM=linux/arm64` for arm64.
