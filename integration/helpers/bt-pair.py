import dbus
import dbus.service
import dbus.mainloop.glib
from gi.repository import GLib
import signal
import sys

dbus.mainloop.glib.DBusGMainLoop(set_as_default=True)

bus = dbus.SystemBus()
BLUEZ = "org.bluez"
ADAPTER = "/org/bluez/hci0"
AGENT = "/org/camilladsp/agent"
PROPS = "org.freedesktop.DBus.Properties"
DEVICE = "org.bluez.Device1"

adapter = dbus.Interface(bus.get_object(BLUEZ, ADAPTER), "org.bluez.Adapter1")
props = dbus.Interface(bus.get_object(BLUEZ, ADAPTER), PROPS)
manager = dbus.Interface(bus.get_object(BLUEZ, "/"), "org.freedesktop.DBus.ObjectManager")
agents = dbus.Interface(bus.get_object(BLUEZ, "/org/bluez"), "org.bluez.AgentManager1")

AUDIO_SOURCE = "0000110a-0000-1000-8000-00805f9b34fb"
ALLOWED = {
    f"0000{uuid}-0000-1000-8000-00805f9b34fb"
    for uuid in ["110a", "110b", "110c", "110d", "110e", "110f"]
}

if len(sys.argv) > 1 and sys.argv[1] == "reset":
    for path, interfaces in manager.GetManagedObjects().items():
        dev = interfaces.get(DEVICE, {})
        if (
            path.startswith(ADAPTER + "/")
            and dev.get("Paired")
            and AUDIO_SOURCE in dev.get("UUIDs", [])
        ):
            print("Removing:", dev.get("Alias", path), flush=True)
            adapter.RemoveDevice(path)

    sys.exit(0)

loop = GLib.MainLoop()

existing = {
    path for path, interfaces in manager.GetManagedObjects().items()
    if interfaces.get(DEVICE, {}).get("Paired")
}

class Rejected(dbus.DBusException):
    _dbus_error_name = "org.bluez.Error.Rejected"

class Agent(dbus.service.Object):
    @dbus.service.method("org.bluez.Agent1", in_signature="ou", out_signature="")
    def RequestConfirmation(self, device, passkey):
        if not device.startswith(ADAPTER + "/"):
            raise Rejected("Wrong adapter")

    @dbus.service.method("org.bluez.Agent1", in_signature="o", out_signature="")
    def RequestAuthorization(self, device):
        if not device.startswith(ADAPTER + "/"):
            raise Rejected("Wrong adapter")

    @dbus.service.method("org.bluez.Agent1", in_signature="os", out_signature="")
    def AuthorizeService(self, device, uuid):
        if not device.startswith(ADAPTER + "/") or uuid.lower() not in ALLOWED:
            raise Rejected("Unsupported service")

    @dbus.service.method("org.bluez.Agent1", in_signature="", out_signature="")
    def Cancel(self):
        pass

    @dbus.service.method("org.bluez.Agent1", in_signature="", out_signature="")
    def Release(self):
        loop.quit()

def check_paired():
    for path, interfaces in manager.GetManagedObjects().items():
        dev = interfaces.get(DEVICE, {})

        if (
            path.startswith(ADAPTER + "/")
            and path not in existing
            and dev.get("Paired")
            and AUDIO_SOURCE in dev.get("UUIDs", [])
        ):
            device_props = dbus.Interface(bus.get_object(BLUEZ, path), PROPS)
            device_props.Set(DEVICE, "Trusted", dbus.Boolean(True))

            print("Paired:", dev.get("Alias", path), flush=True)
            loop.quit()
            return False

    return True

def stop():
    loop.quit()
    return False

agent = Agent(bus, AGENT)

try:
    agents.RegisterAgent(AGENT, "NoInputNoOutput")
    agents.RequestDefaultAgent(AGENT)

    props.Set("org.bluez.Adapter1", "Powered", dbus.Boolean(True))
    props.Set("org.bluez.Adapter1", "PairableTimeout", dbus.UInt32(60))
    props.Set("org.bluez.Adapter1", "DiscoverableTimeout", dbus.UInt32(60))
    props.Set("org.bluez.Adapter1", "Pairable", dbus.Boolean(True))
    props.Set("org.bluez.Adapter1", "Discoverable", dbus.Boolean(True))

    print("Bluetooth pairing open for 60 seconds", flush=True)

    GLib.timeout_add(500, check_paired)
    GLib.timeout_add_seconds(60, stop)
    GLib.unix_signal_add(GLib.PRIORITY_DEFAULT, signal.SIGTERM, stop)
    GLib.unix_signal_add(GLib.PRIORITY_DEFAULT, signal.SIGINT, stop)

    loop.run()

finally:
    for name in ["Discoverable", "Pairable"]:
        try:
            props.Set("org.bluez.Adapter1", name, dbus.Boolean(False))
        except dbus.DBusException:
            pass

    try:
        agents.UnregisterAgent(AGENT)
    except dbus.DBusException:
        pass

    print("Pairing window closed", flush=True)
