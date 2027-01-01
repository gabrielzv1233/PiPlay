#!/bin/bash

service=org.gnome.ShairportSync
path=/org/gnome/ShairportSync
interface=org.gnome.ShairportSync.RemoteControl


for ((i=0; i<20; i++)); do
    if [[ $(busctl --system get-property "$service" "$path" "$interface" Available) == "b true" ]]; then
        break
    fi
    sleep 0.05
done

for ((i=0; i<32; i++)); do
    [[ $(busctl --system get-property "$service" "$path" "$interface" Available) == "b true" ]] || exit 1

    volume=$(busctl --system get-property "$service" "$path" "$interface" AirplayVolume | awk '{print $2}')

    [[ -n "$volume" ]] || exit 1
    awk -v v="$volume" 'BEGIN {exit !(v >= -0.01)}' && exit 0

    busctl --system call "$service" "$path" "$interface" VolumeUp || exit 1
    sleep 0.05
done
