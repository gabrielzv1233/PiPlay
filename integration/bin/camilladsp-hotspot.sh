#!/bin/bash
set -e

if ! iw dev ap0 info >/dev/null 2>&1; then
    iw dev wlan0 interface add ap0 type __ap
fi

nmcli device set ap0 managed yes

if [[ "$(nmcli -g GENERAL.CONNECTION device show ap0)" != "CamillaDSP-Concurrent" ]]; then
    nmcli --wait 30 connection up CamillaDSP-Concurrent ifname ap0
fi
