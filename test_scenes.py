import unittest
from unittest.mock import patch
import cairo
from scenes import Aquarium, clock_face, Weather, W, H


class SceneTests(unittest.TestCase):
    def test_midnight(self):
        def frame(progress):
            surface = cairo.ImageSurface(cairo.FORMAT_ARGB32, W, 182)
            clock_face(cairo.Context(surface), ("23","59"), ("00","00"), progress)
            return bytes(surface.get_data())
        self.assertEqual(len({frame(p) for p in (0, .25, .5, .75, 1)}), 5)

    def test_feeding(self):
        tank = Aquarium()
        with patch("random.uniform", side_effect=lambda a,b: (a+b)/2):
            tank.feed(192, 8)
        self.assertEqual(len(tank.pellets), 5)
        start = tank.last
        for i in range(1, 126):
            tank.update(start + i/25)
        # Pellets would need over ten seconds to sink out of sight.
        self.assertEqual(tank.pellets, [])

    def test_food_limit(self):
        tank = Aquarium()
        for i in range(100):
            tank.feed(10,10)
        self.assertEqual(len(tank.pellets), 35)

    def test_seconds_only(self):
        def frame(progress):
            surface = cairo.ImageSurface(cairo.FORMAT_ARGB32, W, 182)
            clock_face(cairo.Context(surface), ("15","20","41"), ("15","20","42"), progress)
            return bytes(surface.get_data())
        start, end = frame(0), frame(1)
        self.assertEqual(start, end)

    def test_weather(self):
        for code, kind in [(0,"clear"),(2,"partly"),(3,"cloud"),(45,"fog"),
                           (65,"rain"),(75,"snow"),(95,"storm")]:
            for day in (0, 1):
                weather = Weather({"current":{"weather_code":code,"is_day":day}})
                self.assertEqual(weather.kind, kind)
                self.assertEqual(weather.theme == "night", not day)
                frames = []
                for t in (0, .5):
                    s = cairo.ImageSurface(cairo.FORMAT_ARGB32, W, H)
                    weather.draw(cairo.Context(s), t)
                    frames.append(bytes(s.get_data()))
                self.assertNotEqual(*frames)
        dusk = Weather({"current":{"weather_code":0, "is_day":1, "time":"2026-12-30T16:30"},
                        "sunset":"2026-12-30T17:00"})
        self.assertEqual(dusk.theme, "twilight")

    def test_aquarium_animation(self):
        tank = Aquarium()
        surface = cairo.ImageSurface(cairo.FORMAT_ARGB32, W, H)
        tank.draw(cairo.Context(surface), tank.last)
        before = bytes(surface.get_data())
        tank.draw(cairo.Context(surface), tank.last+.06)
        self.assertNotEqual(before, bytes(surface.get_data()))

    def test_night_precipitation(self):
        for code, scene in [(65,"rain"), (75,"snow"), (95,"storm")]:
            weather = Weather({"current":{"weather_code":code,"is_day":0}})
            self.assertEqual(weather.scene, scene)

    def test_tank_layers_move_independently_of_fish(self):
        tank = Aquarium()
        for layer, args in [(tank.aerator, ()), (tank.lighting, ()), (tank.shrimp, ()),
                            (tank.plants, ([(100, 210, 105, "coral")],))]:
            with self.subTest(layer=layer.__name__):
                frames = []
                for t in (0, .8):
                    surface = cairo.ImageSurface(cairo.FORMAT_ARGB32, W, H)
                    layer(cairo.Context(surface), t, *args)
                    frames.append(bytes(surface.get_data()))
                self.assertNotEqual(*frames)

    def test_expanded_school(self):
        tank = Aquarium()
        self.assertEqual(len({fish["image"] for fish in tank.fish}), 6)
        start = tank.last
        for frame in range(400):
            if frame % 100 == 0:
                tank.feed((frame * 17) % W, frame % H)
            tank.update(start + frame / 25)
            for fish in tank.fish:
                self.assertTrue(0 < fish["x"] < W)
                self.assertTrue(12 < fish["y"] < H-40)

    def test_weather_follows_city_clock(self):
        from datetime import datetime
        weather = Weather({"current": {"weather_code": 3, "is_day": 1,
                                       "time": "2026-12-30T16:45"},
                           "sunrise": "2026-12-30T06:52",
                           "sunset": "2026-12-30T17:00", "timezone": "Asia/Shanghai"})
        for clock, phase in [("06:45","night"),("06:52","morning"),("12:00","day"),
                             ("16:59","dusk"),("17:00","night")]:
            weather.set_local_time(datetime.fromisoformat("2026-12-30T"+clock))
            self.assertEqual(weather.phase, phase)
            self.assertEqual(weather.local_time, clock)
            self.assertEqual(weather.scene, "cloud")
