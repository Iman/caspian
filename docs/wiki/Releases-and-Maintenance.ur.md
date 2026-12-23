<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance) | [فارسی](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.fa) | [Русский](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ru) | [中文](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.zh) | [العربية](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.tr) | [اردو](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ur)

</div>

<div dir="rtl" align="right">

<a id="releases-and-maintenance"></a>
# ریلیز اور دیکھ بھال



[Caspian ویکی](https://github.com/Iman/caspian/wiki/Home.ur)

ڈاؤن لوڈ توثیق، اپ ڈیٹس، اور ہٹانے کے دستیاب طریقہ کار کے لیے انسٹالیشن گائیڈ استعمال کریں۔ پیکیجنگ اور ریلیز آٹومیشن ریپوزٹری میں رہتی ہے۔



نسخہ v0.2.14 ٹنل ٹیسٹ میں پورٹ کے ٹکراؤ پر آغاز کی کوششوں کو زیادہ سے زیادہ پانچ تک محدود کرتا ہے۔ اس میں ریگریشن ٹیسٹ شامل ہیں اور مرکزی <span dir="ltr">CI</span> ایکشنز اب <span dir="ltr">Node.js 24</span> پر چلتے ہیں۔ یہ تبدیلیاں [پل ریکویسٹ نمبر 12](https://github.com/Iman/caspian/pull/12) میں شامل ہیں۔

ہر ورژن ٹیگ ریلیز ورک فلو شروع کرتا ہے۔ یہ ورک فلو پہلے بلڈ کے ضروری ٹیسٹ چلاتا ہے۔ پھر یہ <span dir="ltr">Linux</span> بائنری فائلیں اور <span dir="ltr">Windows</span> اور <span dir="ltr">macOS</span> انسٹالر بناتا ہے۔ یہ فائلیں اور `SHA256SUMS`، <span dir="ltr">Actions</span> کے ایک بلڈ آرٹیفیکٹ میں `release-<tag>` کے نام سے محفوظ ہوتے ہیں۔

منصوبے کا نگہبان آرٹیفیکٹ ڈاؤن لوڈ کرتا ہے اور چیک سم اور ورژن کی تصدیق کرتا ہے۔ پھر وہ اپنے <span dir="ltr">GitHub</span> اکاؤنٹ سے تمام فائلیں ریلیز کے مسودے میں اپ لوڈ کرتا ہے اور اسے شائع کرتا ہے۔ اشاعت کے بعد <span dir="ltr">GitHub</span> ٹیگ اور ریلیز فائلوں میں تبدیلی بند کر دیتا ہے۔

لاحقے والے ٹیگ، مثلاً `v1.2.3-rc.1`، پری ریلیز کے طور پر شائع ہونے چاہییں۔ پری ریلیز کو تازہ ترین مستحکم ریلیز کی جگہ نہیں لینی چاہیے۔

- [release.yml](https://github.com/Iman/caspian/blob/main/.github/workflows/release.yml)
- [package.yml](https://github.com/Iman/caspian/blob/main/.github/workflows/package.yml)



<!-- Caspian guide navigation -->

Caspian گائیڈز: [سیٹ اپ اور معاون پروٹوکول](https://github.com/Iman/caspian/wiki/Home.ur) · [ڈی پی آئی کو روکنے کے لیے SNI کی جعل سازی: سیٹ اپ اور حدود](https://github.com/Iman/caspian/wiki/SNI-Spoofing.ur)۔

</div>


<!-- English-source-sha256: a9ab0e86be7d35f94287c908aeec1ca9a0d9077e04d8bc103cab930f647e8798 -->
