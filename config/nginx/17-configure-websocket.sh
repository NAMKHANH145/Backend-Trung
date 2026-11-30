#!/bin/sh
set -eu

# Accept the Go boolean spellings and write only a fixed value into Nginx.
flag=${WEBSOCKET_ENABLED:-false}
flag=${flag#"${flag%%[![:space:]]*}"}
flag=${flag%"${flag##*[![:space:]]}"}
case "$flag" in
    1|t|T|true|TRUE|True) enabled=1 ;;
    *) enabled=0 ;;
esac

mkdir -p /etc/nginx/ws.d
printf '/v1/ws %s;\n' "$enabled" > /etc/nginx/ws.d/enabled.conf
