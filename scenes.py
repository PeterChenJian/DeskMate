"""Cairo artwork for the flip clock, aquarium and weather. Coordinates are logical pixels."""
import cairo
from io import BytesIO
from pathlib import Path
import subprocess
from PIL import Image
from functools import lru_cache
import random
import time
from datetime import datetime
from zoneinfo import ZoneInfo, ZoneInfoNotFoundError
from math import cos, sin, pi, hypot, exp

W, H = 512, 252


@lru_cache(maxsize=64)
def rgb(color):
    return tuple(bytes.fromhex(color)[i] / 255 for i in range(3))


def paint(c, color, alpha=1):
    c.set_source_rgba(*rgb(color), alpha)


@lru_cache(maxsize=16)
def photo(name):
    """The embedded frontend reads from its Go host. Unit tests use source assets."""
    if __name__ == "__main__":
        data = subprocess.check_output([binary, "photo", name])
    else:
        data = (Path(__file__).parent / "assets" / name).read_bytes()
    if name.endswith(".png"):
        return cairo.ImageSurface.create_from_png(BytesIO(data))
    with Image.open(BytesIO(data)) as im:
        pixels = bytearray(im.convert("RGB").tobytes("raw", "BGRX"))
        return cairo.ImageSurface.create_for_data(pixels, cairo.FORMAT_RGB24,
                                                  im.width, im.height)


def background(c, name, offset=0, zoom=1):
    image = photo(name+".jpg")
    c.save()
    c.translate(offset, (1-zoom)*H/2)
    c.scale(W*zoom/image.get_width(), H*zoom/image.get_height())
    c.set_source_surface(image)
    c.get_source().set_extend(cairo.EXTEND_PAD)
    c.paint()
    c.restore()


def rounded(c, x, y, w, h, r):
    c.new_sub_path()
    for i, (cx, cy) in enumerate(((x+w-r, y+r), (x+w-r, y+h-r),
                                  (x+r, y+h-r), (x+r, y+r))):
        c.arc(cx, cy, r, (i-1)*pi/2, i*pi/2)
    c.close_path()


def circle(c, x, y, r):
    c.new_sub_path()
    c.arc(x, y, r, 0, 2*pi)


def tile(c, number, side, scale=1):
    if scale < .01:
        return
    c.save()
    c.scale(1, scale)
    c.rectangle(-88, -76 if side < 0 else 0, 176, 76)
    c.clip()
    rounded(c, -87, -75, 174, 150, 16)
    paint(c, "343640" if side < 0 else "2c2d36")
    c.fill()
    c.select_font_face("DejaVu Sans", cairo.FONT_SLANT_NORMAL, cairo.FONT_WEIGHT_BOLD)
    c.set_font_size(116)
    c.scale(.95, 1.24)
    x, y, w, h, *_ = c.text_extents(number)
    c.move_to(-x-w/2, -y-h/2)
    paint(c, "fffaf0" if side < 0 else "ebe8e3")
    c.show_text(number)
    if scale < 1:
        paint(c, "080911", (1-scale)*.6)
        c.paint()
    c.restore()


def clock_face(c, old, new, progress):
    for index, center in enumerate((121, 391)):
        c.save()
        c.translate(center, 91)
        c.scale(1.33, 1.17)
        prev, cur = old[index], new[index]
        flipping = progress < 1 and prev != cur
        tile(c, cur, -1)
        tile(c, prev if flipping else cur, 1)
        if flipping:
            k = cos(progress*pi)
            tile(c, prev if k > 0 else cur, -1 if k > 0 else 1, abs(k))
        paint(c, "101116")
        c.rectangle(-88, -1.5, 176, 3)
        c.fill()
        for x in (-85, 80):
            rounded(c, x, -7, 5, 14, 2)
            paint(c, "0e0e14")
            c.fill()
        c.restore()
    for y in (72, 110):
        circle(c, W/2, y, 5)
        paint(c, "bab6d8")
        c.fill()


class Aquarium:
    def __init__(self):
        self.pellets = []
        self.fish = []
        # Species, starting position, relative length, cruising velocity and depth.
        school = [
            ("chromis", 122, 54, .46, 44, 54),
            ("chromis", 167, 66, .40, 43, 66),
            ("gramma", 306, 155, .57, 38, 155),
            ("clownfish", 70, 105, .66, 31, 98),
            ("yellow", 264, 96, .67, -25, 94),
            ("tang", 413, 125, .85, -32, 127),
            ("butterfly", 168, 139, .70, 23, 137),
            ("clownfish", 362, 52, .59, -35, 57),
        ]
        for i, (species,x,y,size,vx,depth) in enumerate(school):
            self.fish.append(dict(x=x, y=y, vx=vx, vy=0, size=size, phase=i*2,
                                  image=species+".png", speed=abs(vx), depth=depth))
        self.last = time.monotonic()

    def feed(self, x, y):
        for i in range(5):
            self.pellets.append([min(W-26, max(26, x+random.uniform(-20,20))),
                                 min(H-60, max(14, y-15+random.random()*20)), random.uniform(9,18)])
        self.pellets = self.pellets[-35:]

    def update(self, now):
        dt = min(.08, now-self.last)
        self.last = now
        for p in self.pellets:
            p[1] += p[2]*dt
        self.pellets = [p for p in self.pellets if p[1] < H-46]
        for i, f in enumerate(self.fish):
            x, y = f["x"], f["y"]
            if self.pellets:
                target = min(self.pellets, key=lambda p: hypot(p[0]-x,p[1]-y))
                dx, dy = target[0]-x, target[1]-y
                distance = max(1, hypot(dx, dy))
                vx, vy = dx*93/distance, dy*93/distance
                if distance < 34*f["size"]+3 and dx*f["vx"] >= 0:
                    self.pellets.remove(target)
            else:
                vx = f["speed"]*(1 if f["vx"] >= 0 else -1)
                if x < 50 or x > W-50:
                    vx = 52 if x < 50 else -52
                vy = (f["depth"]+sin(now*.74+i)*17-y)*.96
            # Smooth steering and keep the school from stacking after a meal.
            for other in self.fish:
                if other is f:
                    continue
                gap = 38*(f["size"]+other["size"])
                distance = hypot(x-other["x"], 1.65*(y-other["y"]))
                if distance < gap:
                    force = (1-distance/gap)*58
                    vy += force if y > other["y"] else -force
            blend = 1-exp(-6*dt)
            f["vx"] += (vx-f["vx"])*blend
            f["vy"] += (vy-f["vy"])*blend
            f["phase"] = (f["phase"]+dt*(8+hypot(f["vx"], f["vy"])*.04)) % (2*pi)
            f["x"] = min(W-36, max(36, x+f["vx"]*dt))
            clearance = 24 if f["image"] in ("yellow.png", "butterfly.png") else 17
            f["y"] = min(H-43-clearance, max(13+clearance, y+f["vy"]*dt))

    @staticmethod
    def wave(x, t):
        return sin(t*1.65-x*.023)+.36*sin(t*2.7+x*.041)

    def plants(self, c, t, groups):
        for x, y, height, plant in groups:
            leaf = photo(plant+".png")
            width = height*.90
            # The origin sits at the roots; the tips follow the local water current.
            c.save()
            c.translate(x, y)
            c.transform(cairo.Matrix(1, 0, -.087*self.wave(x, t), 1, 0, 0))
            c.scale(width/leaf.get_width(), height/leaf.get_height())
            c.set_source_surface(leaf, -leaf.get_width()/2, -leaf.get_height())
            c.get_source().set_filter(cairo.FILTER_BILINEAR)
            c.paint()
            c.restore()

    def aerator(self, c, t):
        c.save()
        # Anchor the smaller pump near the right glass. Keep the tube full height.
        c.translate(477, 216)
        c.scale(.50, .50)
        c.translate(-431, -217)
        # Clear air line, submersible pump and perforated diffuser.
        for width, color, opacity in ((5,"071722",.82),(3,"8caeb7",.45),(1,"d9faff",.5)):
            c.move_to(483, -215)
            c.curve_to(483, 71, 483, 147, 437, 183)
            c.set_line_width(width)
            paint(c, color, opacity)
            c.stroke()
        c.save()
        c.translate(431, 217)
        c.scale(1,.24)
        glow(c,0,0,47,"00121a",.95)
        c.restore()
        for x,y,w,h,r in ((426,172,12,15,3),(412,180,40,36,6),(407,210,50,8,3),
                          (386,187,30,9,3)):
            metal = cairo.LinearGradient(x,y,x+w,y)
            for pos, color in ((0,"09161e"),(.18,"51616a"),(.42,"263641"),(1,"071321")):
                metal.add_color_stop_rgb(pos,*rgb(color))
            rounded(c,x,y,w,h,r)
            c.set_source(metal)
            c.fill()
        for i in range(5):
            c.rectangle(420,191+i*3.5,23,1.9)
            paint(c,"020912")
            c.fill()
        for i in range(7):
            circle(c,390+i*3.5,189,1)
            paint(c,"020912")
            c.fill()
        glow(c,441,186,6,"44fff2",.6)
        circle(c,441,186,1.5)
        paint(c,"baffed")
        c.fill()
        c.restore()
        c.save()
        # Stagger bubbles within each nozzle so the column never empties.
        for i in range(49):
            nozzle, index = i%7, i//7
            r = .65+((nozzle*11)%7)*.23
            distance = (t*(42+18*r)+nozzle*31.7+index*200/7)%200
            spread = distance/190
            x = 456.5+nozzle*1.75 + spread*(9*sin(i+t*2)+5*self.wave(462,t))
            y = 201-distance
            if y < 12:
                c.save()
                c.translate(x, 10)
                c.scale(1,.23)
                circle(c,0,0,2+(12-y)*1.5)
                c.set_line_width(.9)
                paint(c,"c5ffff",y/22)
                c.stroke()
                c.restore()
                continue
            circle(c,x,y,r)
            paint(c,"1f5466",.28)
            c.fill_preserve()
            c.set_line_width(.54)
            paint(c,"c4faff",.67)
            c.stroke()
            circle(c,x-r*.34,y-r*.46,r*.28)
            paint(c,"ffffff",.95)
            c.fill()
        c.restore()

    def shrimp(self, c, t):
        # Snowball shrimp follow shallow loops. Rotate along the tangent at the
        # ends of a run instead of flipping the body on a change of direction.
        for i, (home, depth, size) in enumerate(((45,239,.73), (119,225,.86),
                                                (221,239,.94), (274,222,.67),
                                                (353,237,.82), (433,227,.96))):
            clock = t*(.16+.014*i)+i*2.7
            phase = clock+.16*sin(4*clock+i)+.05*sin(6*clock)
            x = home+25*sin(phase)
            y = depth+3.4*cos(phase)+.58*sin(x*.32)
            speed = abs(cos(phase))*(1+.64*cos(4*clock+i)+.30*cos(6*clock))
            beat = 7*t+1.4*sin(t*1.6+i)+i
            c.save()
            c.translate(x,y)
            c.scale(size, size)
            c.save()
            c.scale(1,.24)
            glow(c,0,3,19,"060d12",.96)
            c.restore()
            c.translate(0,-4.4+.42*sin(t*2.2+i))
            # Project a turn in the gravel plane, keeping the feet underneath.
            heading = cos(phase)
            projection = heading / hypot(heading, .27*sin(phase))
            # The cross-section of the shell stays visible when head-on.
            circle(c,0,0,3.15)
            paint(c,"e4f2ee",.86*exp(-12*projection*projection))
            c.fill()
            c.transform(cairo.Matrix(projection or .001, -.23*sin(phase), 0, 1, 0, 0))
            c.rotate(.06*sin(t*1.6+i)+.035*sin(beat*.45))
            c.set_line_cap(cairo.LINE_CAP_ROUND)
            # Fine walking legs and constantly moving feeding appendages.
            for j in range(8):
                root = -4+j*1.42
                reach = (.45+.65*speed)*sin(beat+j*1.85)
                c.move_to(root,.6)
                c.curve_to(root+1,2,root-1+reach,3,root+reach*1.8,4.6)
                c.rel_line_to(.9,.2)
                c.set_line_width(.47)
                paint(c,"f5faf1",.74)
                c.stroke()
            for j in (-1,1):
                c.move_to(7,1)
                c.curve_to(9,1,7,3,9+j*sin(beat*1.4),3.7)
                c.set_line_width(.62)
                paint(c,"fffff5",.86)
                c.stroke()
            # Flexible abdomen and a translucent, fan-shaped telson.
            c.save()
            c.rotate(.065*sin(phase*7+i)+.035*sin(t*3))
            for j in (-1,0,1):
                c.move_to(-9,2)
                c.rel_curve_to(-3,j*2.2,-4,j*2.3,-6,j*2.1+.4)
                c.rel_curve_to(1,1.3,4,.9,6,-j*2.1-.4)
                paint(c,"d6edf0",.53)
                c.fill()
            shell = cairo.LinearGradient(0,-3.3,0,3.8)
            for pos, col, opacity in ((0,"dcf4ff",.85),(.24,"ffffff",.98),
                                      (.6,"e8f3ee",.89),(1,"8aabb7",.72)):
                shell.add_color_stop_rgba(pos,*rgb(col),opacity)
            c.move_to(-11,1.7)
            c.curve_to(-9,-2.8,-5,-4,1,-2.6)
            c.line_to(1,1.8)
            c.curve_to(-4,1,-5,1.7,-10,3.1)
            c.close_path()
            c.set_source(shell)
            c.fill()
            for j in range(5):
                sx = -8.7+j*1.9
                c.move_to(sx,-2.7+.13*(4-j)**2)
                c.rel_curve_to(1.3,.8,1,2.4,.15,3.9-.11*(4-j)**2)
                c.set_line_width(.4)
                paint(c,"859fa7",.54)
                c.stroke()
            c.restore()
            c.move_to(-1,-2.7)
            c.curve_to(3,-3.8,6,-2.1,8,-1.7)
            c.line_to(11,-2.2)
            c.line_to(7.7,.3)
            c.curve_to(6.7,2.7,1.1,2.5,-1,1.6)
            c.close_path()
            c.set_source(shell)
            c.fill()
            circle(c,6.6,-1.2,.87)
            paint(c,"1b252b")
            c.fill()
            circle(c,6.8,-1.5,.24)
            paint(c,"ffffff")
            c.fill()
            for side in (-1,1):
                c.move_to(8,0)
                c.curve_to(12,-2,15,-4+side*2,22,-3+side*4+2.6*sin(phase*6+side))
                c.set_line_width(.39)
                paint(c,"f6fffe",.86)
                c.stroke()
            c.restore()

    def lighting(self, c, t):
        # Refracted highlights move at different speeds on the surface and gravel.
        pattern = photo("caustics.png")
        for y, h, opacity in ((6, 9, .74), (180, 72, .29)):
            c.save()
            c.rectangle(0,y,W,h)
            c.clip()
            c.set_operator(cairo.OPERATOR_ADD)
            # Avoid a visible edge where reflected light reaches the lower glass.
            fade = cairo.LinearGradient(0,y,0,y+h)
            if y > H/2:
                fade.add_color_stop_rgba(0,1,1,1,0)
                fade.add_color_stop_rgba(.48,1,1,1,opacity)
                fade.add_color_stop_rgba(1,1,1,1,opacity)
            for i in (0,1):
                wave = self.wave(240+i*100,t)
                matrix = cairo.Matrix()
                matrix.translate(-51+wave*26, y-h*(.21+.11*sin(t*1.5+i*3)))
                matrix.scale(.61, h*1.54/pattern.get_height())
                matrix.invert()
                source = cairo.SurfacePattern(pattern)
                source.set_matrix(matrix)
                c.set_source(source)
                if y > H/2:
                    c.mask(fade)
                else:
                    c.paint_with_alpha(opacity*(.77+.22*wave))
            c.restore()
        for i in range(9):
            x = 41+i*54
            surge = self.wave(x,t)
            c.save()
            c.translate(x+8*surge, 10)
            c.rotate((x-250)*.00095+.046*surge)
            c.scale(.10+.028*sin(i+t), 1)
            glow(c, 0, 0, 236, "b5faff", .13+.067*surge)
            c.restore()

    def draw(self, c, t):
        self.update(t)
        rounded(c, 0, 0, W, H, 18)
        c.clip()
        background(c, "aquarium")
        self.plants(c, t, ((21,211,137,"grass"), (52,216,78,"fern"),
                           (209,212,88,"grass"), (247,215,59,"fern"),
                           (311,211,97,"grass"), (335,213,74,"coral"),
                           (479,214,119,"grass"), (501,215,92,"fern")))
        self.aerator(c, t)
        self.lighting(c, t)
        for i in range(50):
            x = (i*97)%W+5*sin(t*.7+i)
            y = H-(i*41+t*(7+i%8))%H
            circle(c, x, y, .45+i%5*.24)
            paint(c, "d8fffb", .22+.12*sin(t+i))
            c.fill()
        for i, f in enumerate(self.fish):
            c.save()
            c.translate(f["x"], f["y"]+1.4*sin(t*3+i))
            image = photo(f["image"])
            width, height = image.get_width(), image.get_height()
            size = 81*f["size"]/width
            # Foreshorten the body as it turns, keeping the head facing its target.
            direction = 1 if f["vx"] >= 0 else -1
            turn = min(1, .19+abs(f["vx"])/32)
            c.scale(direction*size, size)
            c.rotate(f["vy"]*.005)
            c.scale(turn, 1)
            c.translate(-width/2, -height/2)
            # Hinge the tail at the narrow caudal peduncle.
            joint = round(width*.20)
            c.save()
            c.rectangle(joint-1, 0, width-joint+1, height)
            c.clip()
            c.set_source_surface(image)
            c.paint()
            c.restore()
            c.translate(joint, height/2)
            phase = f["phase"]
            c.rotate(.095*sin(phase))
            c.scale(.86+.14*cos(phase), 1)
            c.rectangle(-joint, -height/2, joint+1, height)
            c.clip()
            c.set_source_surface(image, -joint, -height/2)
            c.paint()
            c.restore()
        self.plants(c, t, ((14,232,64,"fern"), (54,228,70,"coral"),
                           (82,231,34,"grass"), (168,223,52,"fern"),
                           (197,231,41,"coral"), (291,230,30,"grass"),
                           (365,225,47,"fern"), (405,225,49,"coral")))
        self.shrimp(c, t)
        for x, y, _ in self.pellets:
            circle(c,x,y,2.4)
            paint(c,"914521")
            c.fill()
            circle(c,x-.5,y-.6,1.55)
            paint(c,"ffc36f")
            c.fill()


def glow(c, x, y, radius, color, opacity):
    g = cairo.RadialGradient(x, y, 0, x, y, radius)
    g.add_color_stop_rgba(0, *rgb(color), opacity)
    g.add_color_stop_rgba(1, *rgb(color), 0)
    c.set_source(g)
    c.rectangle(x-radius, y-radius, radius*2, radius*2)
    c.fill()


class Weather:
    def __init__(self, data=None):
        info = data["current"] if data else {}
        code = info.get("weather_code", 0)
        self.wind = min(45, info.get("wind_speed_10m", 8))
        self.day = bool(info.get("is_day", 0))
        self.kind = (
            "storm" if code >= 95 else
            "snow" if 71 <= code <= 77 or code in (85, 86) else
            "rain" if code >= 51 else
            "fog" if code in (45, 48) else
            "cloud" if code == 3 else
            "partly" if code == 2 else "clear")
        self.heavy = code in (55, 65, 67, 75, 82, 86, 95, 96, 99)
        try:
            self.zone = ZoneInfo(data["timezone"]) if data and data.get("timezone") else None
        except ZoneInfoNotFoundError:
            self.zone = None
        self.observed = info.get("time")
        self.sunrise = (data or {}).get("sunrise")
        self.sunset = (data or {}).get("sunset")
        self.set_local_time()
        rng = random.Random(72)
        self.drops = [(rng.uniform(0,W), rng.uniform(0,H+20), rng.uniform(1,2))
                      for _ in range(130 if self.heavy else 66)]

    def set_local_time(self, now=None):
        if now is None:
            now = datetime.now(self.zone) if self.zone or not self.observed else datetime.fromisoformat(self.observed)
        self.local_time = now.strftime("%H:%M")
        minutes = now.hour*60 + now.minute
        self.twilight = False
        self.phase = "day" if self.day else "night"
        self.sun_height = .7
        if self.sunrise and self.sunset:
            rise, setting = (datetime.fromisoformat(s) for s in (self.sunrise, self.sunset))
            start, end = rise.hour*60+rise.minute, setting.hour*60+setting.minute
            if end > start:
                self.day = start <= minutes < end
                self.sun_height = max(0, sin(pi*(minutes-start)/(end-start)))
                self.twilight = self.day and min(minutes-start,end-minutes) <= 60
                self.phase = ("night" if not self.day else "morning" if minutes-start<=60 else
                              "dusk" if end-minutes<=60 else "day")
        elif self.sunset and self.observed:
            self.twilight = self.day and abs((datetime.fromisoformat(self.sunset)-
                                              datetime.fromisoformat(self.observed)).total_seconds()) <= 3600
        if not self.day:
            self.theme = "night"
        elif self.kind in ("clear", "partly", "cloud") and self.twilight:
            self.theme = "twilight"
        else:
            self.theme = "day" if self.kind == "clear" else self.kind
        self.scene = self.theme
        if not self.day and self.kind not in "clear":
            self.scene = self.kind
        if self.twilight and self.kind == "cloud":
            self.scene = "cloud"

    def draw(self, c, t):
        rounded(c, 0, 0, W, H, 18)
        c.clip()
        offset = -.019*W*(1+sin(t*.084))
        background(c, self.scene, offset, 1.04)
        if not self.day and self.scene != "night":
            paint(c, "04102c", .64)
            c.paint()
        if self.twilight:
            glow(c, 389, 100, 257, "ff9963" if self.phase=="dusk" else "ffcc99", .35)
        if self.scene == "night":
            for i in range(56):
                circle(c, (73*i)%W, (43*i)%78, .35+i%3*.15)
                paint(c, "f0fbff", .43+.35*sin(t*1.6+i))
                c.fill()
        if self.day and self.kind in "clear":
            x, y = 380+13*sin(.28*t), 89-92*self.sun_height
            glow(c,x,y,145,"fff0a7",.38+.09*sin(.94*t))
            for i in range(4):
                c.save()
                c.translate(x-37*i,y)
                c.rotate(.52+.08*sin(.45*t+i))
                c.scale(.10+.03*sin(i+t*.5),1)
                glow(c,0,0,213,"ffefbd",.17+.08*sin(.85*t+i))
                c.restore()
        # Two seamless banks of cloud and fog drift at different speeds.
        clouds = photo("mist.png")
        fog = self.kind == "fog"
        strength = {"clear":.13,"partly":.38,"cloud":.61,"fog":.74}.get(self.kind,.36)
        for i in (0,1):
            c.save()
            c.translate((t*(5+self.wind*.46)*(1+.52*i))%W, (85 if fog else 22)+i*53+7*sin(.31*t+i))
            c.scale(W/clouds.get_width(), (154 if fog else 110)/clouds.get_height())
            c.set_source_surface(clouds, 0, -clouds.get_height()/2)
            c.get_source().set_extend(cairo.EXTEND_REPEAT)
            c.rectangle(0,-clouds.get_height()/2,clouds.get_width(),clouds.get_height())
            c.rectangle(-clouds.get_width(),-clouds.get_height()/2,clouds.get_width(),clouds.get_height())
            c.clip()
            c.paint_with_alpha(strength*(1 if self.day else .44))
            c.restore()
        if self.kind == "storm":
            phase = t % 10
            if phase < .86:
                alpha = sin(pi*phase/.86)**2
                glow(c, 380, 70, 165, "cddfff", .65*alpha)
                c.move_to(404, 5)
                for x,y in ((391,28),(396,33),(382,48),(380,63),(361,81),
                            (369,79),(358,100),(345,112),(330,143)):
                    c.line_to(x,y)
                c.move_to(382,48)
                c.rel_line_to(12,13)
                c.rel_line_to(-1,8)
                c.rel_line_to(20,19)
                c.set_line_width(1.25)
                paint(c,"f5fbff",alpha)
                c.stroke()
        if self.kind in ("snow", "rain", "storm"):
            snow = self.kind == "snow"
            for i, (start_x, start_y, rate) in enumerate(self.drops):
                speed = (20 if snow else 170)*rate
                y = (start_y+t*speed)%(H+20)-10
                drift = self.wind*.012
                x = (start_x-y*drift+ (sin(t+i)*9 if snow else 0))%W
                paint(c, "effaff", (.28+i%5*.11) if snow else (.12+i%5*.068))
                if snow:
                    circle(c,x,y,.9+i%4*.45)
                    c.fill()
                else:
                    c.set_line_width(.75+i%3*.22)
                    c.move_to(x,y)
                    c.rel_line_to(-drift*11,11)
                    c.stroke()
        # Reserve contrast behind live readings without dimming the whole sky.
        shade = cairo.LinearGradient(0,0,324,0)
        shade.add_color_stop_rgba(0,.035,.058,.15,.86)
        shade.add_color_stop_rgba(.55,.05,.08,.2,.57)
        shade.add_color_stop_rgba(1,.04,.07,.17,0)
        c.set_source(shade)
        c.paint()


def language_code(preference, locales, available):
    if preference in available:
        return preference
    for locale in locales:
        tag = locale.lower().split(".")[0].replace("_", "-")
        base = tag.split("-")[0]
        if base == "zh":
            return "zh-TW" if set(tag.split("-")) & {"tw", "hk", "mo", "hant"} else "zh-CN"
        if base == "pt":
            return "pt-BR"
        if base in available:
            return base
    return "en"
