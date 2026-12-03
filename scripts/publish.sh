#!/bin/sh
# Run in the public downloads directory. All staging is on its filesystem
# so linking the versioned file and replacing the manifest are atomic.
set -eu
src=$1
version=$2
sha=$3
manifest_sha=$4
leaf="Hush-$version-windows-x64.exe"
latest=Hush-latest.json
stage=$(mktemp -d .hush.XXXXXXXX)
trap 'rm -f -- "$stage/payload" "$stage/manifest"; rmdir -- "$stage"' EXIT
install -m 0644 -- "$src/$leaf" "$stage/payload"
install -m 0644 -- "$src/$latest" "$stage/manifest"
printf '%s  %s\n' "$sha" "$stage/payload" "$manifest_sha" "$stage/manifest" | sha256sum -c -

# Serialize Hush publishers, including concurrent retries of one version.
exec 9<"$(dirname "$src")"
flock -x 9
if [ -f "$latest" ]; then
    old=$(sed -n 's/^.*"version":"\([0-9.]*\)".*$/\1/p' "$latest")
    if [ -z "$old" ] || [ "$(printf '%s\n' "$old" "$version" | sort -V | tail -1)" != "$version" ]; then
        echo "Cannot replace current release $old with $version" >&2
        exit 1
    fi
fi
if [ -e "$leaf" ]; then
    printf '%s  %s\n' "$sha" "$leaf" | sha256sum -c -
else
    ln -T -- "$stage/payload" "$leaf"
fi
mv -fT -- "$stage/manifest" "$latest"
rm -f -- "$src/$leaf" "$src/$latest" "$src/publish.sh"
rmdir -- "$src"
