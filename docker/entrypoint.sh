#!/bin/sh
set -e

# Keep one encryption key across restarts unless the environment provides it.
if [ -z "$APP_KEY" ]; then
    if [ ! -s /data/app.key ]; then
        ./app key:generate --show > /data/app.key
        chmod 600 /data/app.key
    fi
    APP_KEY="$(cat /data/app.key)"
    export APP_KEY
fi

./app migrate --force

exec ./app
