#!/usr/bin/with-contenv bashio

set -x

SITE_DIR=/smartswitches/site

if [[ ! -d "/data" ]]; then
    mkdir /data
fi

/smartswitches/server/server
