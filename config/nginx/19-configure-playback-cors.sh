#!/bin/sh
set -eu

# Only safe, exact HTTP(S) origins may become Nginx configuration. An empty
# list disables cross-origin playback; no input is evaluated as shell code.
mkdir -p /etc/nginx/playback-cors
printf '%s\n' "${CORS_ALLOWED_ORIGINS:-}" | awk '
{
    n = split($0, entries, ",")
    for (i = 1; i <= n; i++) {
        origin = entries[i]
        gsub(/^[[:space:]]+|[[:space:]]+$/, "", origin)
        if (origin == "" && n == 1) continue
        if (origin !~ /^https?:\/\//) exit 1
        host = origin
        sub(/^https?:\/\//, "", host)
        bad = host
        gsub(/[a-zA-Z0-9.:]/, "", bad)
        gsub(/\[/, "", bad)
        gsub(/\]/, "", bad)
        gsub(/-/, "", bad)
        if (host == "" || bad != "") exit 1
        origin = tolower(origin)
        if (origin ~ /^https:\/\//) sub(/:443$/, "", origin)
        if (origin ~ /^http:\/\//) sub(/:80$/, "", origin)
        if (!seen[origin]++) print "\"" origin "\" $http_origin;"
    }
}' > /etc/nginx/playback-cors/origins.conf
