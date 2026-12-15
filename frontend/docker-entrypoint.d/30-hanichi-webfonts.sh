#!/bin/sh
set -eu

root=/usr/share/nginx/html/webfont
sources=/run/hanichi-webfonts
bundle="$sources/bundle/webfonts.tar.gz.b64"

if [ -s "$bundle" ]; then
    archive=$(mktemp)
    trap 'rm -f "$archive"' EXIT
    base64 -d "$bundle" > "$archive"
    mkdir -p "$root"
    tar -xzf "$archive" -C "$root"
    exit 0
fi

for family in pelak licensed; do
    source="$sources/local/$family"
    if [ -d "$source" ]; then
        mkdir -p "$root/$family"
        cp -R "$source/." "$root/$family/"
    fi
done
