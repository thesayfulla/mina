# mina

Learning about linux OS and how containers work

- Namespaces - What you can see
- Control groups - what you can use
- Chroot - Change root


## Setup:
1. Download filesystem
```bash
wget https://dl-cdn.alpinelinux.org/alpine/latest-stable/releases/x86_64/alpine-minirootfs-3.25.0-x86_64.tar.gz
```
2. Extract
```bash
mkdir rootfs
sudo tar -xzf alpine-minirootfs-3.25.0-x86_64.tar.gz -C rootfs
```

3. Build and run
```bash
go build
sudo ./mina run /bin/sh
```