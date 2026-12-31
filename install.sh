#!/bin/sh
# Installs blak on Mac and Linux, for your user account only:
#   curl -fsSL https://raw.githubusercontent.com/Ssaava/blak/main/install.sh | sh
# For a particular version, put BLAK_VERSION=v0.1.0 before "sh".
set -eu

main() {
  repo="https://github.com/Ssaava/blak"
  if [ -n "${BLAK_URL:-}" ]; then url="$BLAK_URL"   # used by the automatic tests
  elif [ -n "${BLAK_VERSION:-}" ]; then url="$repo/releases/download/$BLAK_VERSION"
  else url="$repo/releases/latest/download"; fi

  case "$(uname -s)" in
    Darwin) os=mac ;;
    Linux) os=linux ;;
    *) stop "this system is not supported. On Windows, use install.ps1." ;;
  esac
  case "$(uname -m)" in
    x86_64|amd64) cpu=intel ;;
    arm64|aarch64) cpu=arm ;;
    *) stop "this processor is not supported: $(uname -m)" ;;
  esac

  file="blak-$os-$cpu"
  tmp="$(mktemp -d)"
  trap 'rm -rf "$tmp"' EXIT
  echo "Downloading $file..."
  curl -fsSL "$url/$file" -o "$tmp/$file" || stop "the download failed"
  curl -fsSL "$url/checksums.txt" -o "$tmp/checksums.txt" || stop "the download failed"

  want="$(awk -v f="$file" '$2 == f || $2 == "*" f { print $1 }' "$tmp/checksums.txt")"
  if command -v sha256sum >/dev/null; then got="$(sha256sum "$tmp/$file")"; else got="$(shasum -a 256 "$tmp/$file")"; fi
  [ -n "$want" ] && [ "${got%% *}" = "$want" ] || stop "the download is damaged, please try again"

  dir="$HOME/.local/bin"
  mkdir -p "$dir"
  chmod 755 "$tmp/$file"
  mv -f "$tmp/$file" "$dir/blak"

  case ":$PATH:" in
    *":$dir:"*) ;;
    *)
      case "${SHELL:-}" in
        */zsh) rc="$HOME/.zshrc" ;;
        */bash) rc="$HOME/.bashrc"; [ "$os" = mac ] && rc="$HOME/.bash_profile" ;;
        *) rc="$HOME/.profile" ;;
      esac
      line='export PATH="$HOME/.local/bin:$PATH"'
      grep -qsF "$line" "$rc" || printf '\n%s\n' "$line" >> "$rc"
      ;;
  esac
  "$dir/blak" --version
  echo "Installed. Open a new terminal and type: blak"
}

stop() {
  echo "Error: $1" >&2
  exit 1
}

main
