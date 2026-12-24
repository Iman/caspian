<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Third-Party-Credits) | [فارسی](https://github.com/Iman/caspian/wiki/Third-Party-Credits.fa) | [Русский](https://github.com/Iman/caspian/wiki/Third-Party-Credits.ru) | [中文](https://github.com/Iman/caspian/wiki/Third-Party-Credits.zh) | [العربية](https://github.com/Iman/caspian/wiki/Third-Party-Credits.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Third-Party-Credits.tr) | [اردو](https://github.com/Iman/caspian/wiki/Third-Party-Credits.ur)

</div>

<div dir="rtl" align="right">

<a id="third-party-code-and-credits"></a>
# کد اشخاص ثالث و قدردانی

فایل [NOTICE](https://github.com/Iman/caspian/blob/main/NOTICE) کتابخانه‌های پیوندشده با کاسپین و فایل‌های توزیع آن را فهرست می‌کند.
هر جزء بالادستی مجوز خود را حفظ می‌کند.
شرایط AGPL کاسپین جایگزین اعلان‌های بالادستی نمی‌شود.

<a id="sni-spoofing"></a>
## جعل SNI

کد و ایده اصلی از **[patterniha/SNI-Spoofing](https://github.com/patterniha/SNI-Spoofing)** است.
کاسپین commit با شناسه `13b78cf7e073f38d9cadcff542faf4a00b0a6de2` را بازبینی کرده است.
قالب ClientHello و الگوریتم دست‌دهی، پایه `internal/snispoof` است.
تغییرات کاسپین این موارد را اضافه می‌کند: یکپارچه‌سازی با Go، اعتبارسنجی، مالکیت اتصال، محدودیت منابع، برگرداندن تغییرات و آزمون.

فایل‌های منبع مشتق‌شده، اعلان GPL-3.0-only را حفظ می‌کنند.
متن کامل [مجوز GPL بالادست](https://github.com/Iman/caspian/blob/main/third_party/sni-spoofing/LICENSE.txt) و [انتساب](https://github.com/Iman/caspian/blob/main/third_party/sni-spoofing/README.md) در مخزن باقی می‌ماند.
بخش 13 مجوز GPLv3 ترکیب با کد AGPLv3 را مجاز می‌کند و هر بخش شرایط خود را حفظ می‌کند.
توزیع‌کنندگان باید اعلان‌ها را حفظ کنند، تغییرات را مشخص کنند و منبع متناظر را طبق مجوزهای مربوط ارائه دهند.
ذکر نام به معنی تأیید پروژه از سوی نویسندگان بالادستی نیست.

نسخه Windows x64 از **[WinDivert](https://github.com/basil00/WinDivert/tree/v2.2.2)** ساخته Basil (basil00) و مشارکت‌کنندگان استفاده می‌کند.
کاسپین از مجوز دوگانه آن، LGPL-3.0 را انتخاب می‌کند.
نصب‌کننده شامل این موارد است: درایور و DLL تغییرنیافته، مجموعه کامل مجوزها، انتساب و بایگانی کد منبع نسخه v2.2.2.
[جزئیات توزیع WinDivert](https://github.com/Iman/caspian/blob/main/third_party/windivert/README.md) را ببینید.
نسخه Windows ARM64 شامل WinDivert نیست و نمی‌تواند از این قابلیت SNI استفاده کند.

<a id="ideas-and-acknowledgements"></a>
## ایده‌ها و قدردانی

کاسپین از نویسندگان و مشارکت‌کنندگان این پروژه‌ها نیز برای ایده‌ها و مقایسه‌های پیاده‌سازی که در کار SNI آن مؤثر بوده‌اند قدردانی می‌کند.
کد و فایل‌های اجرایی آن‌ها همراه کاسپین نیست.

| پروژه | نسخه بازبینی‌شده | مجوز و کاربرد |
| --- | --- | --- |
| [selfishblackberry177/sni-spoof](https://github.com/selfishblackberry177/sni-spoof) | `a0d68c6627e0898cf13176e322420743f69d894f` | فایل مجوز پیدا نشد؛ فقط برای مقایسه |
| [ValdikSS/GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI) | `f593a276f9ec753889f80208c6a7c5cf455df94a` | Apache-2.0؛ مرجع روش‌ها |
| [bol-van/zapret](https://github.com/bol-van/zapret) | `87e058624c72863db53bdaf7fb6f16576dddb6ab` | MIT؛ مرجع روش‌ها و عیب‌یابی |
| [Floxu1/UAC-SNI-Spoofer-Android](https://github.com/Floxu1/UAC-SNI-Spoofer-Android) | `c68e350f5f9e9cff308c289db261d7c5d034efa2` | مجوزی در سطح اصلی برنامه پیدا نشد؛ فقط ایده‌ها |
| [therealaleph/sni-spoofing-rust](https://github.com/therealaleph/sni-spoofing-rust) | `d2956025c31d96f0f0a341af4f1a8eda204857c7` | مجوز MIT اعلام کرده است؛ منشأ قالب GPL باید روشن شود؛ کدی کپی نشده است |

<a id="other-distributed-components"></a>
## اجزای دیگر توزیع‌شده

[تجزیه‌کننده لینک‌ها](https://github.com/Iman/caspian/blob/main/third_party/libxray-share/LICENSE) مجوز MIT خود را حفظ می‌کند.
نصب‌کننده‌های Windows فایل‌های اجرایی رسمی Wintun و برنامه‌های کمکی مستقل .NET را هم دارند.
اعلان‌های آن‌ها در [third_party](https://github.com/Iman/caspian/blob/main/third_party) قرار دارد و در کنار برنامه نصب می‌شود.
کتابخانه رابط Wintun برای Go، یک وابستگی زمان اجرا با مجوز MIT در Windows است.

<!-- Caspian guide navigation -->

راهنماهای کاسپین: [راه‌اندازی و پروتکل‌های پشتیبانی‌شده](https://github.com/Iman/caspian/wiki/Home.fa) · [جعل SNI برای عبور از DPI: تنظیم و محدودیت‌ها](https://github.com/Iman/caspian/wiki/SNI-Spoofing.fa).

</div>

<!-- English-source-sha256: 864d784ba0ebb1ea531b44f2c6db08667bd3f5709be5f109e01c5f5c9cd3a768 -->
