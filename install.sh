#!/bin/sh
# Installs scoundrel from the latest GitHub release.
#
#   curl -fsSL https://raw.githubusercontent.com/crung0/scoundrel-cli/main/install.sh | sh
#
# Settings, as environment variables:
#   SCOUNDREL_VERSION      a release tag such as v0.1.0 (default: the latest release)
#   SCOUNDREL_INSTALL_DIR  where to put the binary (default: /usr/local/bin if
#                          writable, otherwise ~/.local/bin)
#   SCOUNDREL_DOWNLOAD_URL where release files are downloaded from, for testing
#                          (default: the GitHub release for SCOUNDREL_VERSION)
set -eu

repo="crung0/scoundrel-cli"
bin="scoundrel"

fail() {
	echo "install.sh: $*" >&2
	exit 1
}

for cmd in curl tar uname mktemp; do
	command -v "$cmd" >/dev/null 2>&1 || fail "$cmd is required"
done

case "$(uname -s)" in
Darwin) os=darwin ;;
Linux) os=linux ;;
*) fail "unsupported system $(uname -s); download a build from https://github.com/$repo/releases" ;;
esac

case "$(uname -m)" in
x86_64 | amd64) arch=amd64 ;;
arm64 | aarch64) arch=arm64 ;;
*) fail "unsupported architecture $(uname -m)" ;;
esac

tag="${SCOUNDREL_VERSION:-}"
if [ -z "$tag" ]; then
	# Follow the /releases/latest redirect to find the newest tag without
	# using the GitHub API, which is rate limited.
	latest=$(curl -fsSL -o /dev/null -w '%{url_effective}' "https://github.com/$repo/releases/latest") ||
		fail "couldn't look up the latest release"
	tag="${latest##*/}"
	case "$tag" in
	v*) ;;
	*) fail "no releases found at https://github.com/$repo/releases" ;;
	esac
fi

archive="${bin}_${tag#v}_${os}_${arch}.tar.gz"
base="${SCOUNDREL_DOWNLOAD_URL:-https://github.com/$repo/releases/download/$tag}"

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

echo "Downloading $bin $tag for $os/$arch..."
curl -fsSL -o "$tmp/$archive" "$base/$archive" || fail "couldn't download $base/$archive"
curl -fsSL -o "$tmp/checksums.txt" "$base/checksums.txt" || fail "couldn't download $base/checksums.txt"

expected=$(awk -v f="$archive" '$2 == f { print $1 }' "$tmp/checksums.txt")
[ -n "$expected" ] || fail "$archive is not listed in checksums.txt"
if command -v sha256sum >/dev/null 2>&1; then
	actual=$(sha256sum "$tmp/$archive" | awk '{ print $1 }')
elif command -v shasum >/dev/null 2>&1; then
	actual=$(shasum -a 256 "$tmp/$archive" | awk '{ print $1 }')
else
	fail "sha256sum or shasum is required to verify the download"
fi
[ "$actual" = "$expected" ] || fail "checksum mismatch for $archive"

tar -xzf "$tmp/$archive" -C "$tmp" "$bin"

dir="${SCOUNDREL_INSTALL_DIR:-}"
if [ -z "$dir" ]; then
	if [ -d /usr/local/bin ] && [ -w /usr/local/bin ]; then
		dir=/usr/local/bin
	else
		dir="$HOME/.local/bin"
	fi
fi
mkdir -p "$dir"
cp "$tmp/$bin" "$dir/$bin"
chmod 755 "$dir/$bin"

echo "Installed $("$dir/$bin" --version) to $dir/$bin"
case ":$PATH:" in
*":$dir:"*) echo "Run it with: $bin" ;;
*) echo "$dir is not on your PATH. Add it, or run $dir/$bin" ;;
esac
