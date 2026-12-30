"""GTK frontend embedded by Go. Hardware access stays in the Go executable."""
import json
import os
import sys
import gi

gi.require_version("Gtk", "4.0")
gi.require_version("Gdk", "4.0")
from gi.repository import Gdk, Gio, GLib, Gtk

from pathlib import Path
binary = sys.argv[1]
APP_ID = "local.DeskMate"
config_dir = Path(GLib.get_user_config_dir())
config = config_dir / "deskmate" / "widget.json"
# On first launch, import the previous app's city and selected page.
source = config if config.exists() else config_dir / "screenpad" / "widget.json"
try:
    settings = json.loads(source.read_text())
except (OSError, ValueError):
    settings = {}
preference = settings.get("language", "auto")
if preference not in languages:
    preference = "auto"
locale_code = language_code(preference, GLib.get_language_names(), languages)
t = languages[locale_code]
APP_NAME = t["app"]
reload_ui = False

def display_name(name):
    for hint, key in (("无 DDC 接口","noBus"), ("需安装 ddcutil","installDDC"), ("检查 DDC/CI","checkDDC")):
        name = name.replace(hint, t[key])
    return name

GLib.set_prgname(APP_ID)
GLib.set_application_name(APP_NAME)
CSS = """
window { background: transparent; color: #f3f2fa; }
popover contents, dropdown listview { background: #252630; color: #f3f2fa; }
.content { background: #17181f; border-radius: 24px; padding: 16px 20px 20px;
           border: 1px solid #393942; }
.card { background: #252630; border-radius: 18px; padding: 16px 20px; }
button, entry { color: #f4f3fc; background: #30313d; border: 0; box-shadow: none; }
button { padding: 4px 12px; border-radius: 14px; min-height: 24px; }
button:hover { background: #454656; }
.tabs { padding: 3px; border-radius: 19px; background: #252630; }
.tabs button { background: transparent; color: #b6b5c3; font-weight: bold; }
.tabs button:hover { color: white; }
.tabs button:checked { background: #c1b6ff; color: #211a42; }
.dismiss { padding: 0; min-width: 30px; min-height: 30px; border-radius: 50%; }
.date { font-size: 18px; font-weight: bold; color: #d3d1db; }
.seconds { color: #c1b6ff; font-weight: bold; font-size: 18px; }
.feed { background: alpha(#092741,.8); margin: 10px; }
.weather { color: white; padding: 22px 26px; border-radius: 18px; }
.weather entry { background: alpha(#161934,.45); border-radius: 12px; padding: 0 10px; }
.weather button { background: alpha(#141933,.56); }
.weather button:hover { background: alpha(#151a35,.8); }
.weather label { color: white; text-shadow: 0 1px 3px alpha(#11152f,.5); }
.temperature { font-size: 72px; font-weight: bold; }
.source { font-size: 12px; color: #e0daf9; }
.title { font-size: 16px; font-weight: bold; }
.badge { background: #403957; color: #c4b8ff; border-radius: 12px; min-width: 40px; min-height: 40px; }
.pad { background: #503735; color: #ffad88; }
.subtitle { color: #aaaab9; font-size: 12px; }
.percent { color: #c5baff; font-size: 17px; font-weight: bold; font-feature-settings: "tnum"; }
scale { padding: 10px 9px; }
scale trough, scale highlight { border: none; border-radius: 10px; min-height: 7px; background: #444653; }
scale highlight { margin: 0; min-width: 2px; background: #ac98ff; }
scale slider { min-width: 16px; min-height: 16px; margin: -7px; background: white;
               border: 3px solid #ac98ff; box-shadow: 0 1px 3px alpha(#282051,.21); }
scale slider:hover { border-color: #d2c8ff; }
scale:disabled highlight { background: #626371; }
scale:disabled slider { border-color: #626371; }
.sun { color: #bdbdcb; }
switch { background: #525462; border: none; min-height: 26px; min-width: 46px; border-radius: 18px; }
switch image { color: transparent; }
switch slider { background: white; border-radius: 50%; min-width: 20px; min-height: 20px; margin: 3px; }
switch:checked { background: #8d72ec; }
.error { color: #ffad88; font-size: 13px; }
"""

def box(vertical=False, spacing=0):
    return Gtk.Box(orientation=Gtk.Orientation.VERTICAL if vertical else Gtk.Orientation.HORIZONTAL,
                   spacing=spacing)

def label(text, style):
    return Gtk.Label(label=text, xalign=0, css_classes=[style])

# Keep animation and pointer coordinates in the same 512 × 252 design space.
PANEL_WIDTH = 672
PANEL_HEIGHT = round(H*PANEL_WIDTH/W)
CLOCK_HEIGHT = round(182*PANEL_WIDTH/W)


class Panel:
    def __init__(self):
        self.config = config
        self.city = settings.get("city", "上海" if locale_code.startswith("zh") else "Shanghai")
        self.mode = None
        self.last_weather = 0
        self.weather_city = None
        self.weather_minute = None
        self.loading = False
        self.tank = Aquarium()
        self.current = self.previous = ("", "")
        self.flip_start = 0
        self.tabs = box(False, 2)
        self.tabs.add_css_class("tabs")
        self.tabs.set_size_request(PANEL_WIDTH, -1)
        self.tabs.set_homogeneous(True)
        self.stack = Gtk.Stack(transition_type=Gtk.StackTransitionType.CROSSFADE,
                               transition_duration=180)
        self.stack.set_size_request(PANEL_WIDTH, PANEL_HEIGHT)
        self.stack.set_hexpand(False)
        clock = box(True, 8)
        self.face = Gtk.Picture()
        self.face.set_size_request(PANEL_WIDTH, CLOCK_HEIGHT)
        frame = Gtk.Overlay()
        frame.set_size_request(PANEL_WIDTH, CLOCK_HEIGHT)
        frame.add_overlay(self.face)
        clock.append(frame)
        footer = box(False, 12)
        footer.set_valign(Gtk.Align.CENTER)
        footer.set_vexpand(True)
        footer.set_margin_start(10)
        footer.set_margin_end(10)
        self.date = label("", "date")
        self.date.set_hexpand(True)
        self.seconds = label("", "seconds")
        footer.append(self.date)
        footer.append(self.seconds)
        clock.append(footer)
        self.stack.add_named(clock, "clock")
        self.stack.add_named(self.weather_page(), "weather")
        aquarium = Gtk.Overlay()
        self.water = Gtk.Picture(tooltip_text=t["feedHint"])
        self.water.set_cursor_from_name("pointer")
        aquarium.set_size_request(PANEL_WIDTH, PANEL_HEIGHT)
        aquarium.add_overlay(self.water)
        click = Gtk.GestureClick()
        click.connect("pressed", lambda _, n, x, y: self.tank.feed(
            x*W/self.water.get_width(), y*H/self.water.get_height()))
        self.water.add_controller(click)
        feed = Gtk.Button(label="＋ " + t["feed"], halign=Gtk.Align.START, valign=Gtk.Align.START,
                          css_classes=["feed"])
        feed.connect("clicked", lambda *_: self.tank.feed(W/2, 8))
        aquarium.add_overlay(feed)
        self.stack.add_named(aquarium, "tank")
        self.buttons = {}
        for name in ("clock", "weather", "tank"):
            button = Gtk.ToggleButton(label=t[name])
            if self.buttons:
                button.set_group(self.buttons["clock"])
            self.buttons[name] = button
            button.connect("toggled", self.select, name)
            self.tabs.append(button)
        self.buttons.get(settings.get("page"), self.buttons["clock"]).set_active(True)

    def save(self):
        try:
            self.config.parent.mkdir(parents=True, exist_ok=True)
            self.config.write_text(json.dumps({"page":self.mode, "city":self.city, "language":preference}))
        except OSError as err:
            print(err, file=sys.stderr)

    def select(self, button, name):
        if not button.get_active():
            return
        if self.mode:
            GLib.source_remove(self.timer)
        self.mode = name
        self.stack.set_visible_child_name(name)
        self.save()
        self.redraw = True
        self.tick()

    def tick(self):
        delay = 1000
        if self.mode == "weather":
            if time.monotonic() - self.last_weather > 900 or not self.last_weather:
                self.query(self.city)
            if self.weather_city and self.weather_minute != int(time.time()//60):
                self.update_local_time()
            visible = self.stack.get_mapped()
            animate = Gtk.Settings.get_default().get_property("gtk-enable-animations")
            if self.redraw or (visible and animate):
                self.render(self.backdrop, H, self.weather.draw, time.monotonic())
                self.redraw = False
            delay = 66 if visible and animate else 1000
        elif self.mode == "tank":
            start = time.monotonic()
            if self.stack.get_mapped() or self.redraw:
                self.render(self.water, H, self.tank.draw, start)
            elapsed_ms = round((time.monotonic()-start)*1000)
            delay = max(8, 40-elapsed_ms) if self.stack.get_mapped() else 400
            self.redraw = False
        else:
            now = datetime.now()
            digits = (now.strftime("%H"), now.strftime("%M"))
            if digits != self.current:
                self.previous = self.current if self.current[0] else digits
                self.current = digits
                self.flip_start = time.monotonic()
                self.redraw = True
            self.date.set_text(f"{now:%Y-%m-%d}    {t['weekdays'].split()[now.weekday()]}")
            self.seconds.set_text(f"{now.second:02d} {t['seconds']}")
            if self.redraw:
                progress = min(1, (time.monotonic()-self.flip_start)/.43)
                if self.previous == digits or not Gtk.Settings.get_default().get_property("gtk-enable-animations"):
                    progress = 1
                self.render(self.face, 182, clock_face, self.previous, digits, progress)
                self.redraw = progress < 1
            delay = 30 if self.redraw else 1001-now.microsecond//1000
        self.timer = GLib.timeout_add(delay, self.tick)
        return False

    def render(self, picture, height, draw, *args):
        scale = max(1, self.stack.get_scale_factor())
        width_px = PANEL_WIDTH*scale
        height_px = round(height*PANEL_WIDTH/W)*scale
        surface = cairo.ImageSurface(cairo.FORMAT_ARGB32, width_px, height_px)
        c = cairo.Context(surface)
        c.scale(width_px/W, height_px/height)
        draw(c, *args)
        surface.flush()
        texture = Gdk.MemoryTexture.new(width_px, height_px,
            Gdk.MemoryFormat.B8G8R8A8_PREMULTIPLIED, GLib.Bytes.new(bytes(surface.get_data())),
            surface.get_stride())
        picture.set_paintable(texture)

    def weather_page(self):
        self.weather = Weather({"current": {"weather_code": 3}})
        frame = Gtk.Overlay()
        frame.set_size_request(PANEL_WIDTH, PANEL_HEIGHT)
        self.backdrop = Gtk.Picture()
        frame.add_overlay(self.backdrop)
        page = box(True, 6)
        frame.add_overlay(page)
        page.add_css_class("weather")
        search = box(False, 8)
        search.set_halign(Gtk.Align.START)
        self.entry = Gtk.Entry(text=self.city, placeholder_text=t["city"], hexpand=True,
                               max_length=32, width_chars=12)
        self.entry.connect("activate", lambda *_: self.query(self.entry.get_text()))
        self.search = Gtk.Button(label=t["search"])
        self.search.connect("clicked", lambda *_: self.query(self.entry.get_text()))
        search.append(self.entry)
        search.append(self.search)
        page.append(search)
        row = box(False, 14)
        row.set_vexpand(True)
        self.temp = label("", "temperature")
        self.sky = label("", "title")
        for item in (self.temp, self.sky):
            row.append(item)
        page.append(row)
        self.detail = label("", "date")
        self.source = label("Open-Meteo", "source")
        page.append(self.detail)
        page.append(self.source)
        return frame

    def query(self, city):
        if self.loading or not city.strip():
            return
        self.loading = True
        self.search.set_sensitive(False)
        if not self.last_weather or city != self.city:
            self.source.set_text(t["loading"])
        job = Gio.Subprocess.new([binary, "weather", city.strip(), locale_code.split("-")[0]], Gio.SubprocessFlags.STDOUT_PIPE)
        job.communicate_utf8_async(None, None, self.weather_done, city.strip())

    def weather_done(self, job, result, city):
        self.loading = False
        self.search.set_sensitive(True)
        self.last_weather = time.monotonic()
        try:
            _, output, _ = job.communicate_utf8_finish(result)
            data = json.loads(output)
            info = data["current"]
        except (GLib.Error, ValueError, KeyError):
            self.source.set_text(t["failed"])
            self.weather_city = None
            return
        self.city = city
        self.save()
        self.weather = Weather(data)
        self.redraw = True
        self.temp.set_text(f"{info['temperature_2m']:.0f}°C")
        self.sky.set_text(t[self.weather.kind])
        self.detail.set_text(f"{t['humidity']} {info['relative_humidity_2m']}%     {t['wind']} {info['wind_speed_10m']:.0f} km/h")
        self.weather_city = data["city"][:12]
        self.update_local_time()

    def update_local_time(self):
        self.weather_minute = int(time.time()//60)
        self.weather.set_local_time()
        self.redraw = True
        self.source.set_text(f"{self.weather_city}  ·  {t['local']} {self.weather.local_time}  ·  "
                             f"{t[self.weather.phase]}  ·  Open-Meteo")


class Controls(Gtk.ApplicationWindow):
    def __init__(self, app):
        super().__init__(application=app, title=APP_NAME, resizable=False)
        self.set_decorated(False)
        self.set_icon_name(APP_ID)
        self.scales, self.values, self.timers, self.pending = {}, {}, {}, {}
        self.syncing = self.busy = self.rescan = False
        self.ids, self.subtitles, self.choices = {}, {}, []
        self.selected = ""
        self.selector = Gtk.MenuButton(icon_name="pan-down-symbolic", tooltip_text=t["select"],
                                       valign=Gtk.Align.CENTER)
        self.selector.set_popover(Gtk.Popover())
        self.mutter = None
        try:
            self.mutter = Gio.DBusProxy.new_for_bus_sync(
                Gio.BusType.SESSION, Gio.DBusProxyFlags.DO_NOT_AUTO_START, None,
                "org.gnome.Mutter.DisplayConfig", "/org/gnome/Mutter/DisplayConfig",
                "org.gnome.Mutter.DisplayConfig", None)
            self.mutter.set_default_timeout(1000)
            self.mutter.connect("g-signal", lambda proxy, sender, name, args:
                                self.read_primary() if name == "MonitorsChanged" else None)
        except GLib.Error:
            pass
        self.switch = Gtk.Switch(valign=Gtk.Align.CENTER, tooltip_text=t["pad"] + " · " + t["power"])
        self.switch.connect("notify::active", self.toggle)
        body = box(True, 12)
        body.add_css_class("content")
        self.set_child(body)
        self.panel = Panel()
        head = box(False, 20)
        head.append(self.panel.tabs)
        handle = Gtk.WindowHandle(hexpand=True, tooltip_text=t["drag"])
        grip = box(False, 9)
        grip.append(Gtk.Image.new_from_icon_name("list-drag-handle-symbolic"))
        grip.append(label(APP_NAME, "title"))
        handle.set_child(grip)
        head.append(handle)
        version = os.getenv("DESKMATE_VERSION", "开发版")
        updated = os.getenv("DESKMATE_UPDATED", "").replace("T", " ")
        about = Gtk.MenuButton(label="v" + version, tooltip_text=t["about"],
                               valign=Gtk.Align.CENTER)
        info = Gtk.Popover()
        details = box(True, 8)
        details.append(label(f"DeskMate  {version}", "title"))
        details.append(label(f"{t['updated']}  {updated}", "subtitle"))
        details.append(label(t["language"] if locale_code == "en" else t["language"] + " / Language", "subtitle"))
        codes = ["auto", *languages]
        picker = Gtk.DropDown.new_from_strings([t["auto"]] + [item["native"] for item in languages.values()])
        picker.set_selected(codes.index(preference))
        def switch_language(widget, _):
            global preference, reload_ui
            preference = codes[widget.get_selected()]
            self.panel.save()
            reload_ui = True
            self.close()
        picker.connect("notify::selected", switch_language)
        details.append(picker)
        info.set_child(details)
        about.set_popover(info)
        head.append(about)
        close = Gtk.Button(icon_name="window-close-symbolic", tooltip_text=t["close"],
                           css_classes=["dismiss"], valign=Gtk.Align.CENTER)
        close.connect("clicked", lambda *_: self.close())
        head.append(close)
        body.append(head)
        row = box(False, 20)
        row.append(self.panel.stack)
        cards = box(True, 12)
        cards.set_size_request(376, -1)
        cards.append(self.card("main", t["main"], t["screen"], "computer-symbolic"))
        cards.append(self.card("pad", t["pad"], t["detecting"], "video-display-symbolic"))
        row.append(cards)
        body.append(row)
        self.error = label("", "error")
        self.error.set_wrap(True)
        self.error.set_max_width_chars(60)
        self.error.set_visible(False)
        body.append(self.error)
        self.refresh({})
        self.read_primary()
        self.connect("close-request", self.closing)
        self.connect("notify::is-active", lambda win, _: self.request() if win.is_active() else None)

    def read_primary(self, *_):
        # Mutter reports screen roles independently of DRM connector ordering.
        self.primary = ""
        if self.mutter:
            try:
                _, _, logical, _ = self.mutter.GetCurrentState()
                self.primary = next((spec[0] for monitor in logical if monitor[4]
                                     for spec in monitor[5]), "")
            except GLib.Error:
                pass
        self.request()

    def choose_display(self, button, device):
        self.selector.popdown()
        if self.busy or self.pending or self.timers:
            return
        self.selected = device
        self.switch.set_sensitive(False)
        self.scales["pad"].set_sensitive(False)
        self.request()

    def show_devices(self, data):
        choices = data.get("choices") or []
        ids = {key: data.get(key+"_id", "") for key in ("main", "pad")}
        for key in list(self.timers):
            if self.ids.get(key) != ids[key]:
                GLib.source_remove(self.timers.pop(key))
        self.ids = ids
        for key in self.ids:
            default = t["select"] if key=="pad" and choices else t["absent"]
            name = display_name(data.get(key+"_name", default))
            self.subtitles[key].set_text(name)
            self.subtitles[key].set_tooltip_text(name)
        self.selector.set_visible(len(choices)>1 or bool(choices and not self.ids["pad"]))
        if self.choices != choices:
            self.choices = choices
            items = box(True, 4)
            for d in choices:
                btn = Gtk.Button(label=display_name(d["name"]))
                btn.connect("clicked", self.choose_display, d["id"])
                items.append(btn)
            self.selector.get_popover().set_child(items)

    def closing(self, *_):
        # Finish a last drag even when the window is closed immediately.
        if self.timers or self.pending:
            GLib.timeout_add(120, self.close)
            return True
        return False

    def card(self, key, title, subtitle, icon):
        card = box(True, 20)
        card.set_vexpand(True)
        card.add_css_class("card")
        top = box(False, 12)
        badge = Gtk.Image.new_from_icon_name(icon)
        badge.set_pixel_size(21)
        badge.add_css_class("badge")
        if key == "pad":
            badge.add_css_class("pad")
        top.append(badge)
        names = box(True, 1)
        names.set_hexpand(True)
        names.append(label(title, "title"))
        self.subtitles[key] = label(subtitle, "subtitle")
        self.subtitles[key].set_ellipsize(3)
        names.append(self.subtitles[key])
        top.append(names)
        if key == "pad":
            top.append(self.selector)
        self.values[key] = label("", "percent")
        top.append(self.values[key])
        if key == "pad":
            top.append(self.switch)
        top.set_vexpand(True)
        top.set_valign(Gtk.Align.CENTER)
        card.append(top)
        row = box(False, 12)
        row.set_vexpand(True)
        row.set_valign(Gtk.Align.CENTER)
        scale = Gtk.Scale.new_with_range(Gtk.Orientation.HORIZONTAL, 1, 100, 1)
        scale.set_hexpand(True)
        scale.set_round_digits(0)
        scale.set_tooltip_text(title + " · " + t["brightness"])
        scale.connect("value-changed", self.adjust, key)
        self.scales[key] = scale
        for size in (14, 21):
            sun = Gtk.Image.new_from_icon_name("display-brightness-symbolic")
            sun.set_pixel_size(size)
            sun.add_css_class("sun")
            row.append(sun)
            if size == 14:
                row.append(scale)
        card.append(row)
        return card

    def toggle(self, switch, _):
        if not self.syncing:
            if "pad" in self.timers:
                GLib.source_remove(self.timers.pop("pad"))
                self.request("pad", str(round(self.scales["pad"].get_value())))
            switch.set_sensitive(False)
            self.scales["pad"].set_sensitive(False)
            self.request("power", "0" if switch.get_active() else "4")

    def adjust(self, scale, key):
        if self.syncing:
            return
        value = round(scale.get_value())
        self.values[key].set_text(f"{value}%")
        if key in self.timers:
            GLib.source_remove(self.timers[key])
        def commit():
            self.timers.pop(key)
            self.request(key, str(value))
            return False
        self.timers[key] = GLib.timeout_add(100, commit)

    def refresh(self, data):
        self.syncing = True
        self.show_devices(data)
        if "power" not in self.pending:
            self.switch.set_active(data.get("power", False))
            self.switch.set_sensitive("power" in data)
        for key, scale in self.scales.items():
            if key in self.timers or key in self.pending:
                continue
            enabled = key in data and (key == "main" or
                      (data.get("power", True) and "power" not in self.pending))
            scale.set_sensitive(bool(enabled))
            scale.set_value(data.get(key, 1))
            text = f"{data[key]}%" if key in data else t["unavailable"]
            if key == "pad" and data.get("power") is False:
                text = t["off"]
            self.values[key].set_text(text)
        self.syncing = False

    # Serialize hardware writes. A newer slider position supersedes a queued one.
    def request(self, key=None, value=None):
        if key:
            target = self.ids["main" if key=="main" else "pad"]
            if not target:
                return
            self.pending[key] = value, target
        if self.busy:
            if key is None:
                self.rescan = True
            return
        self.busy = True
        self.selector.set_sensitive(False)
        args = ["status"]
        target = ""
        self.rescan = False
        if self.pending:
            key = next(iter(self.pending))
            value, target = self.pending.pop(key)
            args = ["set", key, value]
        launcher = Gio.SubprocessLauncher.new(Gio.SubprocessFlags.STDOUT_PIPE)
        launcher.setenv("DESKMATE_PRIMARY", self.primary, True)
        launcher.setenv("DESKMATE_PAD", self.selected, True)
        launcher.setenv("DESKMATE_TARGET", target, True)
        job = launcher.spawnv([binary, *args])
        job.communicate_utf8_async(None, None, self.done)

    def done(self, job, result):
        try:
            _, output, _ = job.communicate_utf8_finish(result)
            data = json.loads(output)
        except (GLib.Error, ValueError):
            data = {"error": t["displayError"]}
        self.refresh(data)
        self.error.set_text(data.get("error", "") if locale_code == "zh-CN" else t["displayError"])
        self.error.set_visible("error" in data)
        self.busy = False
        self.selector.set_sensitive(True)
        if self.pending or self.rescan:
            self.request()

def activate(app):
    if not app.get_windows():
        provider = Gtk.CssProvider()
        provider.load_from_string(CSS)
        Gtk.StyleContext.add_provider_for_display(Gdk.Display.get_default(), provider, 800)
        Controls(app)
    app.get_windows()[0].present()

app = Gtk.Application(application_id=APP_ID)
app.connect("activate", activate)
result = app.run([])
sys.exit(42 if reload_ui else result)
