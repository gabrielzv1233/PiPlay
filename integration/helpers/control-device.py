#!/usr/bin/python3
import dbus
import json
import sys
import re
import fcntl
import os
import subprocess

BLUEZ = 'org.bluez'
DEVICE = 'org.bluez.Device1'
PLAYER = 'org.bluez.MediaPlayer1'
PROPS = 'org.freedesktop.DBus.Properties'
SOURCE = '0000110a-0000-1000-8000-00805f9b34fb'
ADAPTER = '/org/bluez/hci0'


def objects(bus):
    return dbus.Interface(bus.get_object(BLUEZ, '/'), 'org.freedesktop.DBus.ObjectManager').GetManagedObjects(timeout=5)


def audio_devices(objs):
    return {path: d for path, interfaces in objs.items()
            if path.startswith(ADAPTER + '/') and (d := interfaces.get(DEVICE))
            and d.get('Paired') and SOURCE in d.get('UUIDs', [])}


def airplay_progress(value):
    # AirPlay 1 RTP timestamps are unsigned 32-bit sample counters at 44.1 kHz.
    parts = str(value).split('/')
    if len(parts) != 3 or not all(x.isdecimal() for x in parts):
        return None
    start, current, end = map(int, parts)
    if not all(0 <= x < 2**32 for x in (start, current, end)):
        return None
    duration = ((end - start) % 2**32) / 44100
    position = ((current - start) % 2**32) / 44100
    if not 0 < duration <= 86400 or position > duration + 2:
        return None
    return min(position, duration), duration


def snapshot(bus):
    out = {'devices': []}
    try:
        objs = objects(bus)
        for path, d in audio_devices(objs).items():
            out['devices'].append({'mac': str(d['Address']), 'name': str(d.get('Alias', d['Address'])),
                                   'type': str(d.get('Icon', 'phone')), 'trusted': bool(d.get('Trusted')),
                                   'profile': 'A2DP', 'connected': bool(d.get('Connected'))})
    except dbus.DBusException:
        objs = {}
    try:
        mode = open(os.environ.get('PIPLAY_SOURCE_MODE', '/var/lib/camilladsp/source-mode')).read().strip()
    except OSError:
        mode = ''
    out['mode'] = mode
    if mode == 'bluetooth':
        out['protocol'] = 'Bluetooth A2DP'
        if objs:
            connected = sorted(d['mac'] for d in out['devices'] if d['connected'])
            out['receiverConnected'] = bool(connected)
            if connected:
                out['sender'] = ','.join(connected)
        for path, interfaces in objs.items():
            t = interfaces.get('org.bluez.MediaTransport1')
            if t and t.get('Device') in audio_devices(objs):
                codec = {0:'SBC', 1:'MPEG', 2:'AAC', 4:'ATRAC'}.get(int(t.get('Codec', -1)))
                if codec:
                    out['codec'] = codec
                    for d in out['devices']:
                        if d['mac'] == str(objs[t['Device']][DEVICE]['Address']):
                            d['codec'] = codec
        players = [(path,i[PLAYER]) for path,i in objs.items() if PLAYER in i and
                   path.rsplit('/',1)[0] in audio_devices(objs) and
                   objs[path.rsplit('/',1)[0]][DEVICE].get('Connected')]
        if players:
            path, p = next((item for item in players if item[1].get('Status') == 'playing'), players[0])
            out['playerDevice'] = str(objs[path.rsplit('/',1)[0]][DEVICE]['Address'])
            status = str(p.get('Status', ''))
            if status in ('playing', 'paused', 'stopped'):
                out['playing'] = status == 'playing'
            t = p.get('Track', {})
            if t.get('Title'):
                out['track'] = {'title': str(t['Title']), 'artist': str(t.get('Artist','')), 'album': str(t.get('Album',''))}
                if t.get('Item'):
                    out['trackId'] = str(t['Item'])
                for src, dest, obj in [('Duration','duration',t), ('Position','position',p)]:
                    n = int(obj.get(src, -1))
                    if 0 <= n < 0xffffffff:
                        out['track'][dest] = n / 1000
    elif mode == 'airplay':
        out['protocol'] = 'AirPlay'
        remote = {}
        try:
            out['receiver'] = str(bus.get_name_owner('org.gnome.ShairportSync'))
            native = dbus.Interface(bus.get_object('org.gnome.ShairportSync', '/org/gnome/ShairportSync'), PROPS)
            remote = native.GetAll('org.gnome.ShairportSync.RemoteControl', timeout=1)
            if remote.get('Client'):
                out['sender'] = str(remote['Client'])
        except dbus.DBusException as error:
            if error.get_dbus_name() in ('org.freedesktop.DBus.Error.NameHasNoOwner', 'org.freedesktop.DBus.Error.ServiceUnknown'):
                out['receiverConnected'] = False
        try:
            native = dbus.Interface(bus.get_object('org.gnome.ShairportSync', '/org/gnome/ShairportSync'), PROPS)
            props = native.GetAll('org.gnome.ShairportSync', timeout=1)
            protocol = str(props.get('Protocol', ''))
            if protocol:
                out['protocol'] = protocol
            # SourceFormat is not exposed in the installed 4.3.7 API. Only use it if a newer receiver provides it.
            source_format = str(props.get('SourceFormat', ''))
            codec = source_format.split('/')[0].upper()
            if props.get('Active') and codec in ('ALAC', 'AAC', 'PCM', 'LPCM'):
                out['codec'] = codec
        except dbus.DBusException:
            pass
        try:
            p = dbus.Interface(bus.get_object('org.mpris.MediaPlayer2.ShairportSync','/org/mpris/MediaPlayer2'), PROPS).GetAll('org.mpris.MediaPlayer2.Player', timeout=3)
            status = str(p.get('PlaybackStatus',''))
            if status in ('Playing','Paused','Stopped'):
                out['playing'] = status == 'Playing'
            t = p.get('Metadata',{})
            if t.get('xesam:title'):
                out['track'] = {'title': str(t['xesam:title']), 'artist': ', '.join(map(str,t.get('xesam:artist',[]))), 'album': str(t.get('xesam:album',''))}
                if t.get('mpris:trackid'):
                    out['trackId'] = str(t['mpris:trackid'])
                n = int(t.get('mpris:length', -1))
                if n > 0:
                    out['track']['duration'] = n / 1000000
        except dbus.DBusException:
            pass
        if 'playing' not in out and remote.get('PlayerState') in ('Playing', 'Paused', 'Stopped'):
            out['playing'] = remote['PlayerState'] == 'Playing'
        # MPRIS Position is always zero on the installed Shairport build.
        progress = airplay_progress(remote.get('ProgressString', ''))
        if progress:
            out['progressToken'] = str(remote['ProgressString'])
            out['progressPosition'], out['progressDuration'] = progress
    return out


def main():
    if sys.argv[1:] == ['snapshot']:
        print(json.dumps(snapshot(dbus.SystemBus())))
        return
    if len(sys.argv) != 3 or sys.argv[1] not in ('connect-device','disconnect-device','forget-device','device-info') or not re.fullmatch(r'[0-9A-Fa-f]{2}(:[0-9A-Fa-f]{2}){5}',sys.argv[2]):
        raise ValueError('Invalid device command')
    action, mac = sys.argv[1], sys.argv[2].upper()
    with open('/run/camilla-source.lock','a') as lock:
        fcntl.flock(lock,fcntl.LOCK_EX)
        bus = dbus.SystemBus()
        objs = objects(bus)
        pair = next(((p,d) for p,d in audio_devices(objs).items() if str(d['Address']).upper()==mac),None)
        if not pair:
            raise ValueError('Paired audio device not found')
        path, d = pair
        if action == 'device-info':
            print(json.dumps({'mac':mac,'name':str(d.get('Alias',mac)), 'trusted':bool(d.get('Trusted')), 'connected':bool(d.get('Connected')), 'profile':'A2DP'}))
            return
        if action == 'connect-device':
            if subprocess.run(['/usr/bin/systemctl','is-active','--quiet','bluealsa-aplay']).returncode:
                raise ValueError('Select Bluetooth first')
            for other, info in audio_devices(objs).items():
                if other != path and info.get('Connected'):
                    dbus.Interface(bus.get_object(BLUEZ,other),DEVICE).Disconnect(timeout=10)
            dbus.Interface(bus.get_object(BLUEZ,path),DEVICE).ConnectProfile(SOURCE,timeout=15)
        elif action == 'disconnect-device':
            if d.get('Connected'):
                dbus.Interface(bus.get_object(BLUEZ,path),DEVICE).Disconnect(timeout=10)
        else:
            dbus.Interface(bus.get_object(BLUEZ,ADAPTER),'org.bluez.Adapter1').RemoveDevice(path,timeout=10)
        print('Done')


if __name__ == '__main__':
    try:
        main()
    except (dbus.DBusException, OSError, ValueError) as e:
        print(str(e),file=sys.stderr)
        sys.exit(1)
