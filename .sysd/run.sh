#!/bin/sh
# Compile the shop (only if src/ changed since the last build), then run it.
# Both the app and the worker (05) run this; they share the compiled program in /cache.
set -e
mkdir -p /cache/go
bin=/cache/go/shop-$(cat go.mod go.sum src/*.go | md5sum | cut -c1-16)
if [ ! -x "$bin" ]; then
  echo "compiling src/ ..."
  go build -o "$bin.tmp.$$" ./src
  mv -f "$bin.tmp.$$" "$bin"
  ls -t /cache/go/shop-* | tail -n +4 | xargs rm -f   # keep the 3 newest builds
fi
exec "$bin"
