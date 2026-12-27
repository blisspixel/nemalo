#!/usr/bin/env sh
# Nemalo installer for Linux and macOS.
#
#   curl -fsSL https://raw.githubusercontent.com/blisspixel/nemalo/main/scripts/install.sh | sh
#   curl -fsSL https://raw.githubusercontent.com/blisspixel/nemalo/main/scripts/install.sh | sh -s -- --version 0.1.0-alpha.3
#   curl -fsSL https://raw.githubusercontent.com/blisspixel/nemalo/main/scripts/install.sh | sh -s -- --uninstall
#
# Downloads the published release archive for this platform, verifies it against
# the release SHA256SUMS, and installs the single nemalo executable. Nothing else
# is installed, no shell profile is edited, and no data or library is touched.
# NEMALO_INSTALL_DIR overrides the default directory, ~/.local/bin.
set -eu

REPO="blisspixel/nemalo"
DIR="${NEMALO_INSTALL_DIR:-$HOME/.local/bin}"
VERSION=""
UNINSTALL=0

err() {
  echo "nemalo install: $1" >&2
  [ -n "${2:-}" ] && echo "  hint: $2" >&2
  exit 1
}

have() { command -v "$1" >/dev/null 2>&1; }

lookup_hint='pass --version VERSION (see https://github.com/blisspixel/nemalo/releases), or set GITHUB_TOKEN'

# rate_limit_err reports HTTP 403 or 429 from api.github.com. The reset
# header is a unix time. A missing or unreadable header adds no duration.
rate_limit_err() {
  reset=$(awk '
    BEGIN { value = "" }
    {
      line = tolower($0)
      gsub(/\r/, "", line)
      sub(/^[[:space:]]+/, "", line)
      if (line ~ /^x-ratelimit-reset:[[:space:]]*[0-9]+[[:space:]]*$/) {
        sub(/^x-ratelimit-reset:[[:space:]]*/, "", line)
        sub(/[[:space:]]*$/, "", line)
        value = line
      }
    }
    END { print value }
  ' "$1" 2>/dev/null || true)
  detail=""
  if printf '%s' "$reset" | grep -Eq '^[0-9]+$'; then
    now=$(date +%s 2>/dev/null || true)
    if printf '%s' "$now" | grep -Eq '^[0-9]+$'; then
      left=$((reset - now))
      if [ "$left" -ge 0 ]; then
        mins=$(((left + 59) / 60))
        if [ "$mins" -lt 1 ]; then
          mins=1
        fi
        unit=minutes
        if [ "$mins" -eq 1 ]; then
          unit=minute
        fi
        detail=" (resets in about $mins $unit)"
      fi
    fi
  fi
  err "GitHub's API rate limit for this network is used up$detail" "$lookup_hint"
}

usage() {
  echo "usage: install.sh [--version VERSION] [--dir DIRECTORY] [--uninstall]"
}

while [ $# -gt 0 ]; do
  case "$1" in
    --version) [ $# -ge 2 ] || err "--version needs a value"; VERSION=$2; shift 2 ;;
    --version=*) VERSION=${1#*=}; shift ;;
    --dir) [ $# -ge 2 ] || err "--dir needs a value"; DIR=$2; shift 2 ;;
    --dir=*) DIR=${1#*=}; shift ;;
    --uninstall) UNINSTALL=1; shift ;;
    -h|--help) usage; exit 0 ;;
    *) usage >&2; err "unknown option $1" ;;
  esac
done

case "$DIR" in
  /*) ;;
  *) err "install directory must be an absolute path: $DIR" ;;
esac

if [ "$UNINSTALL" -eq 1 ]; then
  if [ -e "$DIR/nemalo" ] || [ -L "$DIR/nemalo" ]; then
    rm -f "$DIR/nemalo"
    echo "removed $DIR/nemalo"
  else
    echo "nothing to remove at $DIR/nemalo"
  fi
  echo "Libraries, intake folders, configuration, and state were not changed."
  exit 0
fi

os=$(uname -s)
case "$os" in
  Linux) os=linux ;;
  Darwin) os=darwin ;;
  MINGW*|MSYS*|CYGWIN*)
    err "this is the Linux and macOS installer" \
      "in PowerShell run: irm https://raw.githubusercontent.com/$REPO/main/scripts/install.ps1 | iex" ;;
  *) err "unsupported operating system $os" "build from source with Go: see the README" ;;
esac
arch=$(uname -m)
case "$arch" in
  x86_64|amd64) arch=amd64 ;;
  aarch64|arm64) arch=arm64 ;;
  *) err "unsupported architecture $arch" "releases provide amd64 and arm64" ;;
esac

valid_version() {
  case "$1" in
    ''|*[!0-9A-Za-z.-]*) return 1 ;;
  esac
  awk -v v="$1" 'BEGIN { exit !(v ~ /^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.]+)?$/) }'
}

valid_download_url() {
  case "$1" in
    https://github.com/*|https://objects.githubusercontent.com/*|https://release-assets.githubusercontent.com/*|https://github-releases.githubusercontent.com/*) ;;
    *) return 1 ;;
  esac
  cr=$(printf '\r')
  nl='
'
  case "$1" in
    *' '*|*'	'*|*'#'*|*"$cr"*|*"$nl"*) return 1 ;;
  esac
  return 0
}

extract_http_code() {
  awk '
    {
      line = tolower($0)
      gsub(/\r/, "", line)
      sub(/^[[:space:]]+/, "", line)
      if (line ~ /^http\/[0-9.]+ [0-9][0-9][0-9]/) {
        split(line, parts, " ")
        code = parts[2]
      }
    }
    END { print code }
  ' "$1" 2>/dev/null || true
}

extract_redirect_location() {
  awk '
    {
      line = $0
      gsub(/\r/, "", line)
      lower = tolower(line)
      if (lower ~ /^location:[[:space:]]*/) {
        sub(/^[^:]*:[[:space:]]*/, "", line)
        loc = line
      }
    }
    END { print loc }
  ' "$1" 2>/dev/null || true
}

resolve_redirect_url() {
  base_url=$1
  loc=$2
  case "$loc" in
    https://*) printf '%s' "$loc" ;;
    /*)
      origin=$(printf '%s' "$base_url" | awk -F/ '{ print $1 "//" $3 }')
      printf '%s%s' "$origin" "$loc"
      ;;
    *) return 1 ;;
  esac
}

# fetch downloads one URL to a new file, capping size ($3, default 128 MiB) and
# restricting every redirect hop to approved GitHub release hosts. It returns
# 22 for an HTTP error response.
fetch() {
  url=$1
  dest=$2
  max_bytes=${3:-134217728}
  attempt=1
  while :; do
    current=$url
    status=0
    hop=0
    while :; do
      rm -f "$dest" "$dest.headers"
      valid_download_url "$current" || err "download redirect outside approved GitHub release hosts" "check the network and retry"
      http_code=""
      if have curl; then
        http_code=$(curl -sS --proto '=https' --tlsv1.2 --connect-timeout 20 --max-redirs 0 --max-filesize "$max_bytes" -D "$dest.headers" -o "$dest" -w '%{http_code}' "$current") || status=$?
        written=23
        if [ "$status" -eq 63 ]; then
          rm -f "$dest" "$dest.headers"
          err "download exceeded maximum allowed size ($max_bytes bytes)" "check the network and retry"
        fi
      elif have wget; then
        wget -q -S --https-only --secure-protocol=TLSv1_2 --timeout=20 --tries=1 --max-redirect=0 -O "$dest" "$current" 2>"$dest.headers" || status=$?
        written=3
        http_code=$(extract_http_code "$dest.headers")
      else
        err "curl or wget is required"
      fi
      http_code=$(printf '%s' "$http_code" | tr -cd '0-9')
      case "$http_code" in
        301|302|303|307|308)
          if [ "$hop" -ge 5 ]; then
            rm -f "$dest" "$dest.headers"
            err "too many download redirects" "check the network and retry"
          fi
          loc=$(extract_redirect_location "$dest.headers")
          rm -f "$dest" "$dest.headers"
          [ -n "$loc" ] || err "download redirect missing Location header" "check the network and retry"
          current=$(resolve_redirect_url "$current" "$loc") || err "download redirect outside approved GitHub release hosts" "check the network and retry"
          status=0
          hop=$((hop + 1))
          continue
          ;;
      esac
      rm -f "$dest.headers"
      break
    done
    if [ "$status" -eq "$written" ]; then
      rm -f "$dest"
      err "could not write $dest" "the folder for temporary files may be full; set TMPDIR to a folder with free space"
    fi
    if [ "$http_code" = "200" ] && [ -s "$dest" ]; then
      got_bytes=$(wc -c < "$dest" | tr -cd '0-9')
      if [ -z "$got_bytes" ] || [ "$got_bytes" -gt "$max_bytes" ]; then
        rm -f "$dest"
        err "download exceeded maximum allowed size ($max_bytes bytes)" "check the network and retry"
      fi
      return 0
    fi
    rm -f "$dest"
    case "$http_code" in
      4??) return 22 ;;
    esac
    if [ "$attempt" -ge 3 ]; then
      return 1
    fi
    sleep $((attempt * 2))
    attempt=$((attempt + 1))
  done
}

sha256() {
  if have sha256sum; then
    sha256sum "$1" | awk '{print $1}'
  elif have shasum; then
    shasum -a 256 "$1" | awk '{print $1}'
  else
    err "sha256sum or shasum is required to verify the download"
  fi
}

# api_fetch downloads one GitHub API URL to $2 and writes response headers to
# $2.headers. A GITHUB_TOKEN, when set, is sent only to api.github.com and only
# through curl's header stdin, so the token is never a process argument. It
# returns 0 on HTTP 200 with a body, 22 on another HTTP status, and 1 when the
# connection fails three times. HTTP 403 and 429 exit with the rate-limit
# message and are not retried. The archive download still uses fetch.
api_fetch() {
  case "$1" in
    https://api.github.com/*) ;;
    *) err "refusing a non-API URL" ;;
  esac
  api_attempt=1
  while :; do
    rm -f "$2" "$2.headers"
    api_status=0
    api_code=""
    if [ -n "${GITHUB_TOKEN:-}" ]; then
      cr=$(printf '\r')
      nl='
'
      case "$GITHUB_TOKEN" in
        *"$cr"*|*"$nl"*) err "GITHUB_TOKEN must not contain line breaks" ;;
      esac
    fi
    if have curl; then
      if [ -n "${GITHUB_TOKEN:-}" ]; then
        api_code=$(printf 'Authorization: Bearer %s\n' "$GITHUB_TOKEN" |
          curl -sS --proto '=https' --tlsv1.2 --connect-timeout 20 --max-redirs 0 --max-filesize 16777216 \
            -D "$2.headers" -H @- -o "$2" -w '%{http_code}' "$1") || api_status=$?
      else
        api_code=$(curl -sS --proto '=https' --tlsv1.2 --connect-timeout 20 --max-redirs 0 --max-filesize 16777216 \
          -D "$2.headers" -o "$2" -w '%{http_code}' "$1") || api_status=$?
      fi
    elif have wget; then
      if [ -n "${GITHUB_TOKEN:-}" ]; then
        rm -f "$2.wgetrc"
        (umask 077 && printf 'header = Authorization: Bearer %s\n' "$GITHUB_TOKEN" > "$2.wgetrc")
        wget --config="$2.wgetrc" -S --https-only --secure-protocol=TLSv1_2 --max-redirect=0 --timeout=20 --tries=1 -O "$2" "$1" 2>"$2.headers" || api_status=$?
        rm -f "$2.wgetrc"
      else
        wget -S --https-only --secure-protocol=TLSv1_2 --max-redirect=0 --timeout=20 --tries=1 -O "$2" "$1" 2>"$2.headers" || api_status=$?
      fi
      api_code=$(extract_http_code "$2.headers")
    else
      err "curl or wget is required"
    fi
    api_code=$(printf '%s' "$api_code" | tr -cd '0-9')
    if [ "$api_code" = "200" ] && [ -s "$2" ]; then
      api_bytes=$(wc -c < "$2" | tr -d '[:space:]')
      case "$api_bytes" in
        ''|*[!0-9]*) err "unable to verify API response size" ;;
      esac
      if [ "$api_bytes" -gt 16777216 ]; then
        rm -f "$2"
        err "API response exceeded 16 MiB limit"
      fi
      return 0
    fi
    if [ "$api_code" = "403" ] || [ "$api_code" = "429" ]; then
      rate_limit_err "$2.headers"
    fi
    case "$api_code" in
      ""|000) ;;
      *) return 22 ;;
    esac
    if [ "$api_attempt" -ge 3 ]; then
      return 1
    fi
    sleep $((api_attempt * 2))
    api_attempt=$((api_attempt + 1))
  done
}

# A full or missing temporary folder falls back to ~/.cache.
work=$(mktemp -d "${TMPDIR:-/tmp}/nemalo-install.XXXXXX" 2>/dev/null) ||
  { mkdir -p "$HOME/.cache" && work=$(mktemp -d "$HOME/.cache/nemalo-install.XXXXXX"); } ||
  err "could not create a temporary folder" "set TMPDIR to a folder with free space"
trap 'rm -rf "$work"' EXIT INT TERM

if [ -z "$VERSION" ]; then
  # /releases/latest excludes prereleases. The list endpoint's order is not
  # semantic version order: on 2026-10-13 its first item was v0.1.0-alpha.9
  # after v0.1.0-alpha.10 was published. Choose the highest version.
  # A GITHUB_TOKEN, when set, is sent only to api.github.com, to avoid the
  # unauthenticated rate limit on shared networks such as CI runners. The
  # header goes through stdin so the token never appears in process arguments.
  # A list that names no release is asked for again, twice: the list API has
  # briefly answered with none while releases existed.
  for attempt in 1 2 3; do
  api_fetch "https://api.github.com/repos/$REPO/releases?per_page=100" "$work/releases.json" ||
    err "could not query the release list" "$lookup_hint"
  VERSION=$(awk '
    function numcmp(a, b, aa, bb) {
      aa = a
      bb = b
      sub(/^0+/, "", aa)
      sub(/^0+/, "", bb)
      if (aa == "") aa = "0"
      if (bb == "") bb = "0"
      if (length(aa) > length(bb)) return 1
      if (length(aa) < length(bb)) return -1
      if (aa > bb) return 1
      if (aa < bb) return -1
      return 0
    }
    function vercmp(a, b, ac, bc, ap, bp, i, c, an, bn, n, as, bs, left, right) {
      ac = a
      bc = b
      sub(/^v/, "", ac)
      sub(/^v/, "", bc)
      ap = ""
      bp = ""
      if (match(ac, /-/)) {
        ap = substr(ac, RSTART + 1)
        ac = substr(ac, 1, RSTART - 1)
      }
      if (match(bc, /-/)) {
        bp = substr(bc, RSTART + 1)
        bc = substr(bc, 1, RSTART - 1)
      }
      split(ac, as, ".")
      split(bc, bs, ".")
      for (i = 1; i <= 3; i++) {
        c = numcmp(as[i], bs[i])
        if (c != 0) return c
      }
      if (ap == "" && bp == "") return 0
      if (ap == "") return 1
      if (bp == "") return -1
      an = split(ap, left, ".")
      bn = split(bp, right, ".")
      n = an
      if (bn < n) n = bn
      for (i = 1; i <= n; i++) {
        if (left[i] ~ /^[0-9]+$/ && right[i] ~ /^[0-9]+$/) c = numcmp(left[i], right[i])
        else if (left[i] ~ /^[0-9]+$/) c = -1
        else if (right[i] ~ /^[0-9]+$/) c = 1
        else if (left[i] > right[i]) c = 1
        else if (left[i] < right[i]) c = -1
        else c = 0
        if (c != 0) return c
      }
      if (an > bn) return 1
      if (an < bn) return -1
      return 0
    }
    BEGIN { best = ""; count = 0; tag = ""; draft = 0; too = 0 }
    /^  \{$/ { tag = ""; draft = 0; next }
    /^    "tag_name": "/ {
      tag = $0
      sub(/^    "tag_name": "/, "", tag)
      sub(/".*$/, "", tag)
      next
    }
    /^    "draft": true[,]?$/ { draft = 1; next }
    /^  \},?$/ {
      count++
      if (count >= 100) { too = 1; exit }
      if (!draft && tag ~ /^v?[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.]+)?$/ && (best == "" || vercmp(tag, best) > 0)) best = tag
      tag = ""
      draft = 0
      next
    }
    END { if (too) print "TOO_MANY"; else if (best != "") print best }
  ' "$work/releases.json") || err "could not read the release list" "pass --version VERSION to skip the lookup"
  [ -z "$VERSION" ] || break
  [ "$attempt" = 3 ] || sleep "$((attempt * 2))"
  done
  [ "$VERSION" != "TOO_MANY" ] || err "the release list is too long to choose a version" "pass --version VERSION"
  # The releases list can omit a published release. On 2026-12-02 it omitted
  # v0.1.0-alpha.28 while the tag and the by-tag release endpoint returned it.
  # A higher tag is used only when that endpoint returns a non-draft release.
  # A bare tag is not a release. One page of 100 tags fails closed.
  tagged=""
  for attempt in 1 2 3; do
    if api_fetch "https://api.github.com/repos/$REPO/tags?per_page=100" "$work/tags.json"; then
      tagged=$(awk -v current="$VERSION" '
        function numcmp(a, b, aa, bb) {
          aa = a
          bb = b
          sub(/^0+/, "", aa)
          sub(/^0+/, "", bb)
          if (aa == "") aa = "0"
          if (bb == "") bb = "0"
          if (length(aa) > length(bb)) return 1
          if (length(aa) < length(bb)) return -1
          if (aa > bb) return 1
          if (aa < bb) return -1
          return 0
        }
        function vercmp(a, b, ac, bc, ap, bp, i, c, an, bn, n, as, bs, left, right) {
          ac = a
          bc = b
          sub(/^v/, "", ac)
          sub(/^v/, "", bc)
          ap = ""
          bp = ""
          if (match(ac, /-/)) {
            ap = substr(ac, RSTART + 1)
            ac = substr(ac, 1, RSTART - 1)
          }
          if (match(bc, /-/)) {
            bp = substr(bc, RSTART + 1)
            bc = substr(bc, 1, RSTART - 1)
          }
          split(ac, as, ".")
          split(bc, bs, ".")
          for (i = 1; i <= 3; i++) {
            c = numcmp(as[i], bs[i])
            if (c != 0) return c
          }
          if (ap == "" && bp == "") return 0
          if (ap == "") return 1
          if (bp == "") return -1
          an = split(ap, left, ".")
          bn = split(bp, right, ".")
          n = an
          if (bn < n) n = bn
          for (i = 1; i <= n; i++) {
            if (left[i] ~ /^[0-9]+$/ && right[i] ~ /^[0-9]+$/) c = numcmp(left[i], right[i])
            else if (left[i] ~ /^[0-9]+$/) c = -1
            else if (right[i] ~ /^[0-9]+$/) c = 1
            else if (left[i] > right[i]) c = 1
            else if (left[i] < right[i]) c = -1
            else c = 0
            if (c != 0) return c
          }
          if (an > bn) return 1
          if (an < bn) return -1
          return 0
        }
        BEGIN { best = ""; count = 0; tag = ""; too = 0 }
        /^  \{$/ { tag = ""; next }
        /^    "name": "/ {
          tag = $0
          sub(/^    "name": "/, "", tag)
          sub(/".*$/, "", tag)
          next
        }
        /^  \},?$/ {
          count++
          if (count >= 100) { too = 1; exit }
          if (tag ~ /^v?[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.]+)?$/ && (best == "" || vercmp(tag, best) > 0)) best = tag
          tag = ""
          next
        }
        END {
          if (too) { print "TOO_MANY"; exit }
          if (best == "") exit
          sub(/^v/, "", best)
          cur = current
          sub(/^v/, "", cur)
          if (cur == "" || vercmp(best, cur) > 0) print best
        }
      ' "$work/tags.json") || err "could not read the tag list" "pass --version VERSION to skip the lookup"
      break
    fi
    [ "$attempt" = 3 ] && err "could not query the tag list" "$lookup_hint"
    sleep "$((attempt * 2))"
  done
  [ "$tagged" != "TOO_MANY" ] || err "the tag list is too long to choose a version" "pass --version VERSION"
  if [ -n "$tagged" ]; then
    for attempt in 1 2 3; do
      status=0
      api_fetch "https://api.github.com/repos/$REPO/releases/tags/v$tagged" "$work/one.json" || status=$?
      if [ "$status" -eq 22 ]; then
        break
      fi
      if [ "$status" -ne 0 ]; then
        [ "$attempt" = 3 ] && err "could not confirm release $tagged" "$lookup_hint"
        sleep "$((attempt * 2))"
        continue
      fi
      draft=$(awk '/^  "draft": true[,]?$/ { print "yes"; exit }' "$work/one.json")
      match=$(awk -v want="$tagged" '
        /^  "tag_name": "/ {
          tag = $0
          sub(/^  "tag_name": "/, "", tag)
          sub(/".*$/, "", tag)
          sub(/^v/, "", tag)
          if (tag == want) print "yes"
          exit
        }
      ' "$work/one.json")
      if [ "$draft" != "yes" ] && [ "$match" = "yes" ]; then
        VERSION=$tagged
      fi
      break
    done
  fi
  [ -n "$VERSION" ] || err "no published release found"
fi
VERSION=${VERSION#v}
valid_version "$VERSION" || err "invalid version $VERSION"

asset="nemalo_${VERSION}_${os}_${arch}.tar.gz"
base="https://github.com/$REPO/releases/download/v$VERSION"
echo "Installing Nemalo $VERSION ($os/$arch) into $DIR"
fetch "$base/SHA256SUMS" "$work/SHA256SUMS" 1048576 || {
  [ $? -eq 22 ] && err "release $VERSION was not found at $base" "check the version, or omit --version for the newest"
  err "could not download $base/SHA256SUMS" "check the network and retry"
}
fetch "$base/$asset" "$work/$asset" 134217728 || {
  [ $? -eq 22 ] && err "release $VERSION has no archive $asset" "releases provide linux and darwin, amd64 and arm64"
  err "could not download $base/$asset" "check the network and retry"
}

expected=$(awk -v name="$asset" '$2 == name || $2 == "*" name { n++; d = tolower($1) } END { if (n == 1) print d }' "$work/SHA256SUMS")
printf '%s\n' "$expected" | grep -Eq '^[0-9a-f]{64}$' ||
  err "SHA256SUMS does not list exactly one valid digest for $asset"
actual=$(sha256 "$work/$asset" | tr 'A-F' 'a-f')
[ "$actual" = "$expected" ] || err "checksum mismatch for $asset (expected $expected, got $actual)" "the download may be corrupt; retry"
echo "Verified SHA-256 $actual"

mkdir "$work/extract"
tar -xzf "$work/$asset" -C "$work/extract" nemalo || err "the archive does not contain the nemalo executable"
[ -f "$work/extract/nemalo" ] && [ ! -L "$work/extract/nemalo" ] || err "the archive member is not a regular file"
chmod 0755 "$work/extract/nemalo"
"$work/extract/nemalo" version >/dev/null || err "the downloaded executable does not run on this system"

mkdir -p "$DIR"
# Replace atomically within the destination directory using an exclusive temp file.
staged=$(mktemp "$DIR/.nemalo.install.XXXXXX") || err "could not stage installation in $DIR"
if ! cat "$work/extract/nemalo" > "$staged" || ! chmod 0755 "$staged" || ! mv -f "$staged" "$DIR/nemalo"; then
  rm -f "$staged"
  err "could not install $DIR/nemalo"
fi
echo "Installed $DIR/nemalo ($("$DIR/nemalo" version | sed -n '1p'))"

case ":$PATH:" in
  *":$DIR:"*) ;;
  *) echo "Note: $DIR is not on PATH. Add it in your shell profile, for example:"
     echo "  export PATH=\"$DIR:\$PATH\"" ;;
esac
echo "Next: nemalo doctor"
