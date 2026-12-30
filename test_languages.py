import json
from pathlib import Path
import unittest

from scenes import language_code


class LanguageTests(unittest.TestCase):
    languages = json.loads(Path(__file__).with_name("languages.json").read_text())

    def test_catalogs(self):
        for code, labels in self.languages.items():
            with self.subTest(code=code):
                self.assertEqual(labels.keys(), self.languages["en"].keys())
                self.assertTrue(all(value.strip() for value in labels.values()))
                self.assertEqual(len(labels["weekdays"].split()), 7)
                self.assertEqual(language_code(code, ["en"], self.languages), code)

    def test_system_and_fallback(self):
        for tag, expected in [("zh_HK.UTF-8", "zh-TW"), ("zh-Hant", "zh-TW"),
                              ("zh_SG", "zh-CN"), ("pt_PT", "pt-BR"),
                              ("de_AT", "de"), ("C", "en")]:
            self.assertEqual(language_code("auto", [tag], self.languages), expected)
        self.assertEqual(language_code("unknown", ["xx", "es_MX"], self.languages), "es")
