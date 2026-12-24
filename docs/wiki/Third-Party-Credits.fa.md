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

روش‌های اتصالی که در v0.3.0 افزوده شده‌اند از منابع زیر استفاده می‌کنند. نسخه و حق نشر هر کدام در [فهرست کامل](https://github.com/Iman/caspian/blob/main/docs/THIRD-PARTY.md) آمده است.

- WireGuard: [wireguard-go](https://github.com/WireGuard/wireguard-go) (MIT)
- AmneziaWG: [amneziawg-go](https://github.com/amnezia-vpn/amneziawg-go) (MIT)
- TUIC v5, Hysteria 1: [sing-quic](https://github.com/sagernet/sing-quic), [sing](https://github.com/sagernet/sing) (GPL-3.0-or-later)
- AnyTLS: [sing-anytls](https://github.com/anytls/sing-anytls) (GPL-3.0-or-later)
- ShadowTLS: [sing-shadowtls](https://github.com/sagernet/sing-shadowtls), [sing-shadowsocks](https://github.com/sagernet/sing-shadowsocks) (GPL-3.0-or-later)
- Mieru: [mieru](https://github.com/enfein/mieru) (GPL-3.0-or-later)
- ShadowsocksR: [mihomo](https://github.com/MetaCubeX/mihomo) (GPL-3.0)
- DNS (dnstt, VayDNS): [VayDNS](https://github.com/net2share/vaydns) (CC0-1.0)
- Juicity: بخش‌هایی برگرفته از [juicity](https://github.com/juicity/juicity) و [daeuniverse/outbound](https://github.com/daeuniverse/outbound) (AGPL-3.0)
- NaiveProxy: کد کاسپین، نوشته‌شده بر پایه شرح عمومی [naiveproxy](https://github.com/klzgrad/naiveproxy)
- Tor: همراه برنامه نیست. خودتان آن را نصب می‌کنید.

<!-- Caspian guide navigation -->

راهنماهای کاسپین: [راه‌اندازی و پروتکل‌های پشتیبانی‌شده](https://github.com/Iman/caspian/wiki/Home.fa) · [جعل SNI برای عبور از DPI: تنظیم و محدودیت‌ها](https://github.com/Iman/caspian/wiki/SNI-Spoofing.fa).

</div>

<!-- English-source-sha256: e0ffa8423ab28bef91c85065291feb03af19adac9e0cbc0472ee3331c835151a -->
