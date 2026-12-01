#!/bin/sh
# Install tail-f. See https://github.com/haohuman/tail-f
set -eu

repo="haohuman/tail-f"
version="${TAIL_F_VERSION:-}"
prefix="${PREFIX:-}"

usage() {
	cat <<'EOF'
Usage: install.sh [--version vX.Y.Z] [--prefix DIR]

Download the tail-f binary for this system, verify its SHA-256 checksum,
and install it. The default location is /usr/local/bin when that directory
is writable, otherwise ~/.local/bin.

  curl -fsSL https://raw.githubusercontent.com/haohuman/tail-f/main/install.sh | sh
EOF
}

while [ $# -gt 0 ]; do
	case "$1" in
	--version)
		version="${2:-}"
		if [ -z "$version" ]; then
			echo "tail-f: --version needs a value" >&2
			exit 1
		fi
		shift 2
		;;
	--prefix)
		prefix="${2:-}"
		if [ -z "$prefix" ]; then
			echo "tail-f: --prefix needs a value" >&2
			exit 1
		fi
		shift 2
		;;
	-h | --help)
		usage
		exit 0
		;;
	*)
		echo "tail-f: unknown argument: $1" >&2
		usage >&2
		exit 1
		;;
	esac
done

os=$(uname -s)
arch=$(uname -m)
case "$os" in
Linux) goos=linux ;;
Darwin) goos=darwin ;;
*)
	echo "tail-f: unsupported system: $os" >&2
	exit 1
	;;
esac
case "$arch" in
x86_64 | amd64) goarch=amd64 ;;
arm64 | aarch64) goarch=arm64 ;;
*)
	echo "tail-f: unsupported architecture: $arch" >&2
	exit 1
	;;
esac

if [ -z "$version" ]; then
	version=$(curl -fsSL "https://api.github.com/repos/${repo}/releases/latest" |
		sed -n 's/.*"tag_name": *"\([^"]*\)".*/\1/p' | head -n 1)
	if [ -z "$version" ]; then
		echo "tail-f: could not determine the latest release" >&2
		exit 1
	fi
fi
case "$version" in
v*) ;;
*) version="v${version}" ;;
esac

archive="tail-f_${version#v}_${goos}_${goarch}.tar.gz"
base="https://github.com/${repo}/releases/download/${version}"

if [ -n "$prefix" ]; then
	bindir="${prefix}/bin"
else
	if [ -w /usr/local/bin ] || { [ ! -e /usr/local/bin ] && [ -w /usr/local ]; }; then
		bindir="/usr/local/bin"
	else
		bindir="${HOME}/.local/bin"
	fi
fi
mkdir -p "$bindir"

workdir=$(mktemp -d)
cleanup() { rm -rf "$workdir"; }
trap cleanup EXIT INT TERM

echo "Downloading ${archive}" >&2
curl -fsSL --retry 3 -o "${workdir}/${archive}" "${base}/${archive}"
curl -fsSL --retry 3 -o "${workdir}/checksums.txt" "${base}/checksums.txt"

want=$(awk -v file="$archive" '$2 == file { print $1; exit }' "${workdir}/checksums.txt")
if [ -z "$want" ]; then
	echo "tail-f: no checksum for ${archive}" >&2
	exit 1
fi
if command -v sha256sum >/dev/null 2>&1; then
	got=$(sha256sum "${workdir}/${archive}" | awk '{ print $1 }')
elif command -v shasum >/dev/null 2>&1; then
	got=$(shasum -a 256 "${workdir}/${archive}" | awk '{ print $1 }')
else
	echo "tail-f: need sha256sum or shasum to verify the download" >&2
	exit 1
fi
if [ "$got" != "$want" ]; then
	echo "tail-f: checksum mismatch for ${archive}" >&2
	exit 1
fi

tar -xzf "${workdir}/${archive}" -C "$workdir"
if [ ! -f "${workdir}/tail-f" ]; then
	echo "tail-f: archive did not contain tail-f" >&2
	exit 1
fi
cp "${workdir}/tail-f" "${bindir}/tail-f"
chmod 755 "${bindir}/tail-f"

echo "Installed ${bindir}/tail-f (${version})" >&2
case ":${PATH}:" in
*":${bindir}:"*) ;;
*)
	echo "Add ${bindir} to PATH to run tail-f" >&2
	;;
esac
