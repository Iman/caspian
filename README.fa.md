<div dir="rtl" align="right">

# Caspian-BYOC

[**دانلود آخرین نسخه**](https://github.com/Iman/caspian/releases/latest) | [**باز کردن ویکی**](https://github.com/Iman/caspian/wiki/Home.fa)

<div dir="ltr" align="left">

[English](README.md) | [فارسی](README.fa.md) | [Русский](README.ru.md) | [中文](README.zh.md) | [العربية](https://github.com/Iman/caspian/wiki/Home.ar) | [اردو](https://github.com/Iman/caspian/wiki/Home.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Home.tr)

</div>

<div dir="ltr" align="left">

[![ci](https://github.com/Iman/caspian/actions/workflows/ci.yml/badge.svg)](https://github.com/Iman/caspian/actions/workflows/ci.yml) [![release](https://img.shields.io/github/v/release/Iman/caspian?label=release)](https://github.com/Iman/caspian/releases/latest) [![licence AGPL-3.0-or-later](https://img.shields.io/badge/licence-AGPL--3.0--or--later-blue)](LICENSE) [![platform Windows, macOS, Raspberry Pi and Linux](https://img.shields.io/badge/platform-Windows%20%7C%20macOS%20%7C%20Raspberry%20Pi%20%7C%20Linux-blue)](https://github.com/Iman/caspian/releases/latest) [![container](https://img.shields.io/badge/ghcr.io-caspian-blue)](https://github.com/Iman/caspian/pkgs/container/caspian) [![CodeQL](https://github.com/Iman/caspian/actions/workflows/codeql.yml/badge.svg)](https://github.com/Iman/caspian/actions/workflows/codeql.yml) [![downloads](https://img.shields.io/github/downloads/Iman/caspian/total)](https://github.com/Iman/caspian/releases/latest) [![website](https://img.shields.io/website?url=https%3A%2F%2Fiman.github.io%2Fcaspian%2F)](https://iman.github.io/caspian/) [![Ask DeepWiki](https://img.shields.io/badge/Ask-DeepWiki-blue)](https://deepwiki.com/Iman/caspian)

</div>

کاسپین یک هات‌اسپات وای‌فای برای همه دستگاه‌های خانه می‌سازد. برنامه‌ای برای <span dir="ltr">Windows</span>، <span dir="ltr">macOS</span>، <span dir="ltr">Linux</span>، <span dir="ltr">Raspberry Pi</span> و <span dir="ltr">Orange Pi Zero</span> است. همه دستگاه‌های متصل به هات‌اسپات از راه سرور پروکسی شما به اینترنت وصل می‌شوند.

![دستگاه‌های شما به وای‌فای دستگاه کاسپین وصل می‌شوند. دستگاه کاسپین با کانفیگی که پیست کرده‌اید وصل می‌شود و همه چیز را به سرورِ خودتان در خارج تونل می‌کند، پس مودمِ خانه و شرکتِ اینترنتی فقط یک اتصالِ رمزگذاری‌شده به یک آدرس می‌بینند، نه اینکه شما چه باز می‌کنید.](docs/images/flow-fa.svg)

## فهرست

1. [شرح](#شرح)
2. [نیازمندی‌ها](#نیازمندی‌ها)
3. [اتصال سخت‌افزار](#اتصال-سخت‌افزار)
4. [نصب کاسپین](#نصب-کاسپین)
5. [کار با کاسپین](#کار-با-کاسپین)
6. [روش‌های اتصال](#روش‌های-اتصال)
7. [قالب‌های کانفیگ](#قالب‌های-کانفیگ)
8. [کنترل‌های ضد DPI](#کنترل‌های-ضد-dpi)
9. [محدودیت‌ها](#محدودیت‌ها)
10. [سابقه آزمون](#سابقه-آزمون)
11. [حذف نصب](#حذف-نصب)
12. [راهنماها](#راهنماها)
13. [گزارش مشکل](#گزارش-مشکل)
14. [پروانه](#پروانه)
15. [تاریخچه ستاره‌ها](#تاریخچه-ستاره‌ها)

## شرح

کاسپین را روی یک کامپیوتر نصب می‌کنید. دستگاه‌های دیگر به برنامه <span dir="ltr">VPN</span> یا کانفیگ نیاز ندارند. این دستگاه‌ها را می‌توانید وصل کنید:

- گوشی‌ها و تبلت‌ها
- تلویزیون‌های هوشمند و تی‌وی‌باکس‌ها
- کنسول‌های بازی
- لپ‌تاپ‌ها
- لوازم خانگی که از وای‌فای استفاده می‌کنند

کانفیگ خودتان را در پنل کاسپین پیست می‌کنید. <span dir="ltr">BYOC</span> یعنی «کانفیگ خودتان را بیاورید». کاسپین کانفیگ یا سرور ارائه نمی‌دهد.

اگر کانفیگی از کار بیفتد، آن را در یک جا عوض می‌کنید. دستگاه‌های دیگر را تغییر نمی‌دهید.

اگر تونل قطع شود، کاسپین ترافیک هات‌اسپات را مسدود می‌کند. این ترافیک را مستقیم به اینترنت نمی‌فرستد.

پنل به زبان‌های انگلیسی و فارسی در دسترس است. کاسپین حساب کاربری و تله‌متری ندارد. پنل فقط زمانی از اینترنت داده می‌گیرد که برای یک نشانی اشتراک ذخیره‌شده دکمه تازه‌سازی (<span dir="ltr">Refresh</span>) را بزنید.

![پنل کاسپین، متصل](docs/images/panel-fa.png)

این تصویر صفحه در تاریخ 2026-09-03 از یک <span dir="ltr">Raspberry Pi 5</span> گرفته شده است. رمز شبکه، نام کانفیگ و آدرس سرور جایگزین شده‌اند. کد اتصال تار شده است.

![Caspian Control در Windows](docs/images/caspian-control-windows.png)

![Caspian Control در macOS](docs/images/caspian-control-macos.png)

## نیازمندی‌ها

| سیستم | نسخه | پردازنده |
|---|---|---|
| <span dir="ltr">Windows</span> | <span dir="ltr">Windows 10</span> نسخه 2004 یا جدیدتر، <span dir="ltr">Windows 11</span> | <span dir="ltr">x64, ARM64</span> |
| <span dir="ltr">macOS</span> | 13 یا جدیدتر | <span dir="ltr">Intel</span>، <span dir="ltr">Apple silicon</span> |
| <span dir="ltr">Linux</span> و <span dir="ltr">Raspberry Pi</span> | <span dir="ltr">systemd 240</span> یا جدیدتر | <span dir="ltr">x86-64, ARM64, ARMv7, ARMv6</span> |

این موارد را هم لازم دارید:

- اتصال اینترنت
- آداپتور وای‌فای که بتواند هات‌اسپات بسازد
- کانفیگی از ارائه‌دهنده خودتان

حداقل حافظه و سرعت پردازنده اندازه‌گیری نشده است.

برای <span dir="ltr">Windows 7</span> از یک ماشین مجازی لینوکس استفاده کنید. [کاسپین روی ویندوز 7](docs/WINDOWS-7.fa.md) ([English](docs/WINDOWS-7.md)) را بخوانید. این روش روی یک کامپیوتر <span dir="ltr">Windows 7</span> آزمایش نشده است.

## اتصال سخت‌افزار

کامپیوتر را با کابل اترنت به مودم خود وصل کنید. برای هات‌اسپات از وای‌فای داخلی استفاده کنید. این چیدمان برای بیشتر کامپیوترها بهترین نقطه شروع است.

در این شکل، [1] مودم شما، [2] دستگاه کاسپین و [3] دستگاه شما است.

<div dir="ltr" align="left">

```text
A  [1] --ETH--> [2] --built-in Wi-Fi--> [3]
B  [1] --ETH--> [2] --USB Wi-Fi-------> [3]
C  [1] --Wi-Fi A--> [2] --Wi-Fi B----> [3]
D  [1] --Wi-Fi--> [2: one radio] --Wi-Fi--> [3]
```

</div>

| چیدمان | <span dir="ltr">Linux</span> و <span dir="ltr">Raspberry Pi</span> | <span dir="ltr">macOS</span> |
|---|---|---|
| A. ورودی اترنت، خروجی وای‌فای داخلی | پشتیبانی می‌شود، اگر درایور بتواند هات‌اسپات بسازد | پشتیبانی می‌شود |
| B. ورودی اترنت، خروجی وای‌فای <span dir="ltr">USB</span> | پشتیبانی می‌شود، اگر درایور از حالت نقطه دسترسی (<span dir="ltr">AP</span>) پشتیبانی کند | پشتیبانی نمی‌شود |
| C. دو آداپتور وای‌فای | پشتیبانی می‌شود، اگر آداپتور B از حالت <span dir="ltr">AP</span> پشتیبانی کند | با وای‌فای <span dir="ltr">USB</span> پشتیبانی نمی‌شود |
| D. یک آداپتور وای‌فای برای هر دو | پشتیبانی می‌شود، اگر درایور بتواند هر دو را هم‌زمان انجام دهد | پشتیبانی نمی‌شود |

در <span dir="ltr">Windows</span>، آداپتور وای‌فای باید از <span dir="ltr">Mobile Hotspot</span> پشتیبانی کند.

آداپتور وای‌فایی که می‌تواند به شبکه وصل شود، همیشه نمی‌تواند هات‌اسپات بسازد. در لینوکس، <code dir="ltr">caspian check</code> نشان می‌دهد که آداپتور این توانایی را دارد یا نه.

## نصب کاسپین

### <span dir="ltr">Windows</span> و <span dir="ltr">macOS</span>

1. [آخرین نسخه](https://github.com/Iman/caspian/releases/latest) را باز کنید.
2. فایل مخصوص سیستم خود را دانلود کنید.
3. جمع وارسی فایل را با <code dir="ltr">SHA256SUMS</code> مقایسه کنید.
4. مراحل راهنمای [Windows](https://github.com/Iman/caspian/wiki/Install-Windows.fa) یا [macOS](https://github.com/Iman/caspian/wiki/Install-macOS.fa) را انجام دهید.

### <span dir="ltr">Linux</span> و <span dir="ltr">Raspberry Pi</span>

1. این فرمان را اجرا کنید:

   <div dir="ltr" align="left">

       sudo /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Iman/caspian/main/install.sh)"

   </div>

2. آدرس پنل و رمز اولیه‌ای را که نصب‌کننده نشان می‌دهد یادداشت کنید.

برای ساختن برنامه ویندوز از کد منبع، [راهنمای ساخت ویندوز](docs/WINDOWS-BUILD.fa.md) را بخوانید.

## کار با کاسپین

1. آدرس پنل را در مرورگر باز کنید.
2. با رمز پنل وارد شوید.
3. کانفیگ خود را پیست کنید.
4. اگر کانفیگ بیش از یک سرور دارد، یک سرور را انتخاب کنید.
5. کلید را بزنید.
6. هر دستگاه را به وای‌فای کاسپین وصل کنید. از رمز یا کد <span dir="ltr">QR</span> که پنل نشان می‌دهد استفاده کنید.

اگر اتصال برقرار نشد، پیام داخل پنل را بخوانید. سپس [راهنمای عیب‌یابی](https://github.com/Iman/caspian/wiki/Troubleshooting.fa) را بخوانید.

## روش‌های اتصال

کاسپین از 18 روش اتصال پشتیبانی می‌کند.

نکته: روش‌های جدول دوم در نسخه <code dir="ltr">v0.3.0</code> تازه هستند.

### روش‌های موجود در <span dir="ltr">v0.2.14</span>

| روش | چه چیزی پیست شود | <span dir="ltr">UDP</span> |
|---|---|---|
| <span dir="ltr">VLESS</span> | <code dir="ltr">vless://</code> | بله |
| <span dir="ltr">VMess</span> | <code dir="ltr">vmess://</code> | بله |
| <span dir="ltr">Trojan</span> | <code dir="ltr">trojan://</code> | بله |
| <span dir="ltr">Shadowsocks</span> | <code dir="ltr">ss://</code> | بله |
| <span dir="ltr">SOCKS</span> | <code dir="ltr">socks://</code> | بله |
| <span dir="ltr">Hysteria2</span> | <code dir="ltr">hysteria2://</code>، <code dir="ltr">hy2://</code> | بله |

### روش‌های تازه

| روش | چه چیزی پیست شود | <span dir="ltr">UDP</span> |
|---|---|---|
| <span dir="ltr">WireGuard</span> | فایل <code dir="ltr">.conf</code>، <code dir="ltr">wireguard://</code> | بله |
| <span dir="ltr">AmneziaWG</span> | فایل <code dir="ltr">.conf</code> | بله |
| <span dir="ltr">TUIC v5</span> | <code dir="ltr">tuic://</code> | بله |
| <span dir="ltr">AnyTLS</span> | <code dir="ltr">anytls://</code> | بله |
| <span dir="ltr">Mieru</span> | <code dir="ltr">mierus://</code>، <code dir="ltr">mieru://</code> | بله |
| <span dir="ltr">Juicity</span> | <code dir="ltr">juicity://</code> | بله |
| <span dir="ltr">Hysteria 1</span> | <code dir="ltr">hysteria://</code>، کانفیگ کلاینت <span dir="ltr">JSON</span> | بله |
| <span dir="ltr">ShadowsocksR</span> | <code dir="ltr">ssr://</code> | بله |
| <span dir="ltr">NaiveProxy</span> | <code dir="ltr">naive+https://</code>، فایل <code dir="ltr">config.json</code> از <span dir="ltr">NaiveProxy</span> | خیر |
| <span dir="ltr">ShadowTLS</span> | کانفیگ <span dir="ltr">sing-box</span> یا <span dir="ltr">Clash</span> | خیر |
| <span dir="ltr">Tor</span> با پل | خط‌های پل، هر کدام در یک سطر | خیر |
| تونل <span dir="ltr">DNS</span> | شیء <span dir="ltr">JSON</span> که در [راهنمای پروتکل‌ها](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.fa) آمده است | خیر |

«بله» در ستون <span dir="ltr">UDP</span> یعنی آن روش می‌تواند <span dir="ltr">UDP</span> را حمل کند. سرور شما هم باید آن را مجاز کرده باشد.

<span dir="ltr">VLESS</span>، <span dir="ltr">VMess</span> و <span dir="ltr">Trojan</span> می‌توانند از این ترابری‌ها استفاده کنند: <span dir="ltr">raw (tcp), ws, grpc, httpupgrade, xhttp, mkcp</span>. بعضی ترکیب‌های روش، ترابری و امنیت کار نمی‌کنند. فهرست کامل در [راهنمای پروتکل‌ها](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.fa) آمده است.

## قالب‌های کانفیگ

این قالب‌ها را می‌توانید پیست کنید:

- یک لینک یا فهرستی از لینک‌ها
- محتوای اشتراک <span dir="ltr">Base64</span>
- <span dir="ltr">YAML</span> از <span dir="ltr">Clash</span> و <span dir="ltr">Clash.Meta</span>
- <span dir="ltr">Xray JSON</span>، یک کانفیگ یا فهرستی از کانفیگ‌ها
- <span dir="ltr">sing-box JSON</span>
- <span dir="ltr">SIP008</span>

کاسپین فقط سرورها را از کانفیگ برمی‌دارد. از قواعد مسیریابی یا تنظیمات <span dir="ltr">DNS</span> آن استفاده نمی‌کند.

اگر کاسپین نتواند از کانفیگی استفاده کند، پنل دلیل آن را نشان می‌دهد.

هشدار: از لینک‌های <code dir="ltr">ss://</code> که به افزونه نیاز دارند استفاده نکنید. کاسپین پارامتر <code dir="ltr">plugin=</code> را نادیده می‌گیرد و پیامی نشان نمی‌دهد.

می‌توانید یک نشانی اشتراک را در پنل ذخیره کنید. وقتی دکمه تازه‌سازی (<span dir="ltr">Refresh</span>) را بزنید، کاسپین فهرست تازه را از درون تونل می‌گیرد.

## کنترل‌های ضد <span dir="ltr">DPI</span>

بازرسی عمیق بسته (<span dir="ltr">DPI</span>) آغاز یک اتصال را می‌خواند. شبکه از نتیجه آن برای مسدود کردن اتصال استفاده می‌کند. کاسپین سه کنترل اختیاری دارد:

| کنترل | کارکرد |
|---|---|
| نام جعلی سرور (جعل <span dir="ltr">SNI</span>) | پیش از اتصال واقعی، یک سلام <span dir="ltr">TLS</span> با نام سرور دیگری می‌فرستد |
| تقسیم <span dir="ltr">TCP</span> | نخستین سلام <span dir="ltr">TLS</span> را در دو بخش می‌فرستد |
| تقسیم رکورد <span dir="ltr">TLS</span> | سلام <span dir="ltr">TLS</span> را به دو رکورد تقسیم می‌کند |

می‌توانید کنترل‌ها را با هم یا جداگانه به کار ببرید. این کنترل‌ها با <span dir="ltr">VLESS</span>، <span dir="ltr">VMess</span> و <span dir="ltr">Trojan</span> روی <span dir="ltr">IPv4</span> و <span dir="ltr">TCP</span> کار می‌کنند. دو کنترل تقسیم به <span dir="ltr">TLS</span> ساده نیاز دارند. کنترل‌ها با کانفیگ بدون رمزنگاری کار نمی‌کنند. کنترل‌ها بررسی گواهی را تغییر نمی‌دهند.

نتیجه در هر شبکه متفاوت است. آزمون‌ها روی یک کامپیوتر نشان می‌دهند که داده درست می‌ماند. نشان نمی‌دهند که کنترل‌ها از فیلتر ارائه‌دهنده عبور می‌کنند. [تنظیم و محدودیت‌های <span dir="ltr">SNI</span>](docs/SNI.fa.md) را بخوانید.

## محدودیت‌ها

- دستگاه کاسپین باید روشن بماند.
- فقط دستگاه‌های متصل به وای‌فای کاسپین از سرور پروکسی استفاده می‌کنند.
- <span dir="ltr">NaiveProxy</span>، <span dir="ltr">ShadowTLS</span>، <span dir="ltr">Tor</span> و تونل <span dir="ltr">DNS</span> ترافیک <span dir="ltr">UDP</span> را حمل نمی‌کنند. کاسپین با این روش‌ها <span dir="ltr">UDP</span> را مسدود می‌کند. بعضی تماس‌ها و بازی‌ها کار نمی‌کنند.
- <span dir="ltr">Tor</span> همراه برنامه نیست. باید خودتان آن را نصب کنید. پنل مراحل را نشان می‌دهد.
- <span dir="ltr">Mieru</span> به ساعت درست روی دستگاه کاسپین نیاز دارد.
- <span dir="ltr">ShadowsocksR</span> از رمزنگاری قدیمی استفاده می‌کند که حفاظت ضعیفی دارد. رمز <code dir="ltr">none</code> در آن داده را رمز نمی‌کند.
- کلاینت <span dir="ltr">NaiveProxy</span> در کاسپین از کد <span dir="ltr">Chromium</span> استفاده نمی‌کند. شناسایی آن آسان‌تر از کلاینت اصلی است.
- کاسپین هنگام شروع، برای روش‌هایی که با <span dir="ltr">UDP</span> به سرور وصل می‌شوند سرور را بررسی نمی‌کند.
- یک شبکه می‌تواند هر یک از این روش‌ها را مسدود کند.
- در <span dir="ltr">Windows</span>، اگر سرویس کاسپین از کار بیفتد، هات‌اسپات متوقف می‌شود و کامپیوتر دوباره از اتصال اینترنت خودش استفاده می‌کند. محافظت برای دستگاه‌های متصل است.

هشدار: اگر می‌توانید کانفیگ <span dir="ltr">TLS</span> یا <span dir="ltr">REALITY</span> بگیرید، از کانفیگ بدون رمزگذاری استفاده نکنید. بدون رمزگذاری، ارائه‌دهنده اینترنت شما می‌تواند آدرس‌هایی را که بازدید می‌کنید ببیند. همچنین می‌تواند اطلاعات ورود داخل کانفیگ را کپی کند. پنل برای این کانفیگ‌ها هشدار نشان می‌دهد.

## سابقه آزمون

| آزمون | روش‌ها | نتیجه |
|---|---|---|
| گوشی واقعی روی هات‌اسپات واقعی، با ثبت آدرس خروجی | <span dir="ltr">VLESS</span> با <span dir="ltr">REALITY</span>، <span dir="ltr">WebSocket</span>، <span dir="ltr">HTTPUpgrade</span> و <span dir="ltr">XHTTP</span> | موفق |
| آزمون خودکار از راه یک سرور آزمایشی محلی | هر 18 روش | موفق |
| سرور واقعی روی اینترنت، از <span dir="ltr">Linux</span>، دستگاه تونل خاموش، 23 دسامبر 2026: ترافیک وب، و <span dir="ltr">UDP</span> در روش‌هایی که آن را حمل می‌کنند | همه روش‌های تازه به جز تونل <span dir="ltr">DNS</span>. <span dir="ltr">Tor</span> فقط با بریج <code dir="ltr">obfs4</code> | موفق |
| گوشی واقعی روی هات‌اسپات، <span dir="ltr">Windows 11</span>، 23 دسامبر 2026 | <span dir="ltr">VLESS</span> با <span dir="ltr">REALITY</span>، <span dir="ltr">TUIC v5</span> | موفق |
| گوشی واقعی روی هات‌اسپات، <span dir="ltr">Raspberry Pi 5</span>، اینترنت و هات‌اسپات روی وای‌فای داخلی در 2.4 گیگاهرتز، 23 دسامبر 2026 | <span dir="ltr">VLESS</span> با <span dir="ltr">REALITY</span> | موفق |
| گوشی واقعی روی هات‌اسپات واقعی | همه روش‌های دیگر | انجام نشده |

آزمون خودکار <span dir="ltr">Tor</span> به جای <span dir="ltr">Tor</span> از یک برنامه جایگزین استفاده می‌کند.

آزمایش نشده است: تونل <span dir="ltr">DNS</span> روی سرور واقعی؛ سایر روش‌های تازه از راه هات‌اسپات؛ ارائه‌دهنده تجاری؛ بریج‌های <code dir="ltr">webtunnel</code> و <code dir="ltr">meek_lite</code>؛ سرعت؛ کاسپین روی کامپیوتری که <span dir="ltr">Docker</span> هم اجرا می‌کند؛ هات‌اسپات <span dir="ltr">macOS</span> با این نسخه.

جزئیات هر روش در [راهنمای پروتکل‌ها](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.fa) آمده است. [<span dir="ltr">README</span> نسخه <span dir="ltr">v0.2.14</span>](https://github.com/Iman/caspian/blob/v0.2.14/README.fa.md) ([نسخه انگلیسی](https://github.com/Iman/caspian/blob/v0.2.14/README.md)) سابقه کامل آزمون‌های اوت و سپتامبر 2026 را نگه می‌دارد.

برای اجرای آزمون‌ها، [توسعه و آزمون](https://github.com/Iman/caspian/wiki/Development-and-Testing.fa) را بخوانید. برای طراحی و نمودارهای شبکه، [معماری](https://github.com/Iman/caspian/wiki/Architecture.fa) را بخوانید.

## حذف نصب

این مراحل برای <span dir="ltr">Linux</span> و <span dir="ltr">Raspberry Pi</span> است. برای سیستم‌های دیگر، راهنمای نصب را بخوانید.

1. این فرمان را اجرا کنید:

   <div dir="ltr" align="left">

       sudo /usr/local/bin/caspian-uninstall

   </div>

2. وقتی برنامه حذف درباره <code dir="ltr">/var/lib/caspian</code> می‌پرسد، انتخاب کنید که کانفیگ ذخیره‌شده بماند یا نه.

برنامه حذف، تنظیمات شبکه را برمی‌گرداند و فایل‌های کاسپین را پاک می‌کند. <code dir="ltr">hostapd</code>، <code dir="ltr">dnsmasq</code> و بسته‌های دیگر را پاک نمی‌کند.

| گزینه | کارکرد |
|---|---|
| <code dir="ltr">--dry-run</code> | هر کار را نشان می‌دهد و چیزی را تغییر نمی‌دهد |
| <code dir="ltr">--purge -y</code> | کانفیگ ذخیره‌شده و حساب <code dir="ltr">caspian</code> را هم بدون پرسیدن پاک می‌کند |
| <code dir="ltr">--force</code> | وقتی تنظیمات شبکه قابل بازگرداندن نیست، نرم‌افزار را حذف می‌کند |

اگر از <code dir="ltr">--force</code> استفاده کردید، پس از پایان کار برنامه حذف، کامپیوتر را دوباره راه‌اندازی کنید.

اگر برنامه حذف روی کامپیوتر نیست، این فرمان را اجرا کنید:

<div dir="ltr" align="left">

    sudo /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Iman/caspian/main/uninstall.sh)"

</div>

## راهنماها

<div dir="ltr" align="left">

| <span dir="rtl">موضوع</span> | English | فارسی | Русский | 中文 | العربية | اردو | Türkçe |
|---|---|---|---|---|---|---|---|
| <span dir="rtl">شروع کار</span> | [English](https://github.com/Iman/caspian/wiki/Getting-Started) | [فارسی](https://github.com/Iman/caspian/wiki/Getting-Started.fa) | [Русский](https://github.com/Iman/caspian/wiki/Getting-Started.ru) | [中文](https://github.com/Iman/caspian/wiki/Getting-Started.zh) | [العربية](https://github.com/Iman/caspian/wiki/Getting-Started.ar) | [اردو](https://github.com/Iman/caspian/wiki/Getting-Started.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Getting-Started.tr) |
| <span dir="rtl">نصب</span> | [English](https://github.com/Iman/caspian/wiki/Installation) | [فارسی](https://github.com/Iman/caspian/wiki/Installation.fa) | [Русский](https://github.com/Iman/caspian/wiki/Installation.ru) | [中文](https://github.com/Iman/caspian/wiki/Installation.zh) | [العربية](https://github.com/Iman/caspian/wiki/Installation.ar) | [اردو](https://github.com/Iman/caspian/wiki/Installation.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Installation.tr) |
| <span dir="rtl">نصب در Linux و Raspberry Pi</span> | [English](https://github.com/Iman/caspian/wiki/Install-Linux) | [فارسی](https://github.com/Iman/caspian/wiki/Install-Linux.fa) | [Русский](https://github.com/Iman/caspian/wiki/Install-Linux.ru) | [中文](https://github.com/Iman/caspian/wiki/Install-Linux.zh) | [العربية](https://github.com/Iman/caspian/wiki/Install-Linux.ar) | [اردو](https://github.com/Iman/caspian/wiki/Install-Linux.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Install-Linux.tr) |
| <span dir="rtl">نصب در macOS</span> | [English](https://github.com/Iman/caspian/wiki/Install-macOS) | [فارسی](https://github.com/Iman/caspian/wiki/Install-macOS.fa) | [Русский](https://github.com/Iman/caspian/wiki/Install-macOS.ru) | [中文](https://github.com/Iman/caspian/wiki/Install-macOS.zh) | [العربية](https://github.com/Iman/caspian/wiki/Install-macOS.ar) | [اردو](https://github.com/Iman/caspian/wiki/Install-macOS.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Install-macOS.tr) |
| <span dir="rtl">نصب در Windows</span> | [English](https://github.com/Iman/caspian/wiki/Install-Windows) | [فارسی](https://github.com/Iman/caspian/wiki/Install-Windows.fa) | [Русский](https://github.com/Iman/caspian/wiki/Install-Windows.ru) | [中文](https://github.com/Iman/caspian/wiki/Install-Windows.zh) | [العربية](https://github.com/Iman/caspian/wiki/Install-Windows.ar) | [اردو](https://github.com/Iman/caspian/wiki/Install-Windows.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Install-Windows.tr) |
| <span dir="rtl">پروتکل‌ها و ترابری‌ها</span> | [English](https://github.com/Iman/caspian/wiki/Protocols-and-Transports) | [فارسی](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.fa) | [Русский](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ru) | [中文](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.zh) | [العربية](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ar) | [اردو](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.tr) |
| <span dir="rtl">معماری و جریان داده</span> | [English](https://github.com/Iman/caspian/wiki/Architecture) | [فارسی](https://github.com/Iman/caspian/wiki/Architecture.fa) | [Русский](https://github.com/Iman/caspian/wiki/Architecture.ru) | [中文](https://github.com/Iman/caspian/wiki/Architecture.zh) | [العربية](https://github.com/Iman/caspian/wiki/Architecture.ar) | [اردو](https://github.com/Iman/caspian/wiki/Architecture.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Architecture.tr) |
| <span dir="rtl">پنل و تنظیمات</span> | [English](https://github.com/Iman/caspian/wiki/Panel-and-Configuration) | [فارسی](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.fa) | [Русский](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.ru) | [中文](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.zh) | [العربية](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.ar) | [اردو](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.tr) |
| <span dir="rtl">امنیت و حریم خصوصی</span> | [English](https://github.com/Iman/caspian/wiki/Security-and-Privacy) | [فارسی](https://github.com/Iman/caspian/wiki/Security-and-Privacy.fa) | [Русский](https://github.com/Iman/caspian/wiki/Security-and-Privacy.ru) | [中文](https://github.com/Iman/caspian/wiki/Security-and-Privacy.zh) | [العربية](https://github.com/Iman/caspian/wiki/Security-and-Privacy.ar) | [اردو](https://github.com/Iman/caspian/wiki/Security-and-Privacy.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Security-and-Privacy.tr) |
| <span dir="rtl">توسعه و آزمون</span> | [English](https://github.com/Iman/caspian/wiki/Development-and-Testing) | [فارسی](https://github.com/Iman/caspian/wiki/Development-and-Testing.fa) | [Русский](https://github.com/Iman/caspian/wiki/Development-and-Testing.ru) | [中文](https://github.com/Iman/caspian/wiki/Development-and-Testing.zh) | [العربية](https://github.com/Iman/caspian/wiki/Development-and-Testing.ar) | [اردو](https://github.com/Iman/caspian/wiki/Development-and-Testing.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Development-and-Testing.tr) |
| <span dir="rtl">عیب‌یابی و نقص‌های شناخته‌شده</span> | [English](https://github.com/Iman/caspian/wiki/Troubleshooting) | [فارسی](https://github.com/Iman/caspian/wiki/Troubleshooting.fa) | [Русский](https://github.com/Iman/caspian/wiki/Troubleshooting.ru) | [中文](https://github.com/Iman/caspian/wiki/Troubleshooting.zh) | [العربية](https://github.com/Iman/caspian/wiki/Troubleshooting.ar) | [اردو](https://github.com/Iman/caspian/wiki/Troubleshooting.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Troubleshooting.tr) |
| <span dir="rtl">انتشار و نگهداری</span> | [English](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance) | [فارسی](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.fa) | [Русский](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ru) | [中文](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.zh) | [العربية](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ar) | [اردو](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.tr) |
| <span dir="rtl">پروانه و منابع پروژه</span> | [English](https://github.com/Iman/caspian/wiki/Licence-and-Credits) | [فارسی](https://github.com/Iman/caspian/wiki/Licence-and-Credits.fa) | [Русский](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ru) | [中文](https://github.com/Iman/caspian/wiki/Licence-and-Credits.zh) | [العربية](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ar) | [اردو](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Licence-and-Credits.tr) |
| <span dir="rtl">نقشه مستندات</span> | [English](https://github.com/Iman/caspian/wiki/Documentation-Map) | [فارسی](https://github.com/Iman/caspian/wiki/Documentation-Map.fa) | [Русский](https://github.com/Iman/caspian/wiki/Documentation-Map.ru) | [中文](https://github.com/Iman/caspian/wiki/Documentation-Map.zh) | [العربية](https://github.com/Iman/caspian/wiki/Documentation-Map.ar) | [اردو](https://github.com/Iman/caspian/wiki/Documentation-Map.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Documentation-Map.tr) |
| <span dir="rtl">ترجمه‌ها</span> | [English](https://github.com/Iman/caspian/wiki/Translations) | [فارسی](https://github.com/Iman/caspian/wiki/Translations.fa) | [Русский](https://github.com/Iman/caspian/wiki/Translations.ru) | [中文](https://github.com/Iman/caspian/wiki/Translations.zh) | [العربية](https://github.com/Iman/caspian/wiki/Translations.ar) | [اردو](https://github.com/Iman/caspian/wiki/Translations.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Translations.tr) |
| <span dir="rtl">الگوی صفحه</span> | [English](https://github.com/Iman/caspian/wiki/Page-Template) | [فارسی](https://github.com/Iman/caspian/wiki/Page-Template.fa) | [Русский](https://github.com/Iman/caspian/wiki/Page-Template.ru) | [中文](https://github.com/Iman/caspian/wiki/Page-Template.zh) | [العربية](https://github.com/Iman/caspian/wiki/Page-Template.ar) | [اردو](https://github.com/Iman/caspian/wiki/Page-Template.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Page-Template.tr) |

</div>

## گزارش مشکل

یک [گزارش مشکل](https://github.com/Iman/caspian/issues/new?template=bug_report.yml) باز کنید. نام روش و پیام خطا را بنویسید.

هشدار: کانفیگ، رمزها یا آدرس سرور خود را نفرستید. گزارش عمومی است.

## پروانه

AGPL-3.0-or-later. [LICENSE](LICENSE) | [NOTICE](NOTICE) | [English](https://github.com/Iman/caspian/wiki/Licence-and-Credits) | [فارسی](https://github.com/Iman/caspian/wiki/Licence-and-Credits.fa) | [Русский](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ru) | [中文](https://github.com/Iman/caspian/wiki/Licence-and-Credits.zh) | [العربية](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ar) | [اردو](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Licence-and-Credits.tr)

<!-- SNI upstream credits -->

منابع جعل <span dir="ltr">SNI</span>: [patterniha/SNI-Spoofing](https://github.com/patterniha/SNI-Spoofing) (<span dir="ltr">GPL-3.0</span>)، همراه با <span dir="ltr">WinDivert</span> (<span dir="ltr">LGPL-3.0</span>) روی <span dir="ltr">Windows x64</span>.

منابع روش‌های اتصال افزوده‌شده:

- WireGuard: [wireguard-go](https://github.com/WireGuard/wireguard-go) (<span dir="ltr">MIT</span>)
- AmneziaWG: [amneziawg-go](https://github.com/amnezia-vpn/amneziawg-go) (<span dir="ltr">MIT</span>)
- TUIC v5, Hysteria 1: [sing-quic](https://github.com/sagernet/sing-quic), [sing](https://github.com/sagernet/sing) (<span dir="ltr">GPL-3.0-or-later</span>)
- AnyTLS: [sing-anytls](https://github.com/anytls/sing-anytls) (<span dir="ltr">GPL-3.0-or-later</span>)
- ShadowTLS: [sing-shadowtls](https://github.com/sagernet/sing-shadowtls), [sing-shadowsocks](https://github.com/sagernet/sing-shadowsocks) (<span dir="ltr">GPL-3.0-or-later</span>)
- Mieru: [mieru](https://github.com/enfein/mieru) (<span dir="ltr">GPL-3.0-or-later</span>)
- ShadowsocksR: [mihomo](https://github.com/MetaCubeX/mihomo) (<span dir="ltr">GPL-3.0</span>)
- DNS (dnstt, VayDNS): [VayDNS](https://github.com/net2share/vaydns) (<span dir="ltr">CC0-1.0</span>)
- Juicity: بخش‌هایی برگرفته از [juicity](https://github.com/juicity/juicity) و [daeuniverse/outbound](https://github.com/daeuniverse/outbound) (<span dir="ltr">AGPL-3.0</span>)
- NaiveProxy: کد کاسپین، نوشته‌شده بر پایه شرح عمومی [naiveproxy](https://github.com/klzgrad/naiveproxy)
- Tor: همراه برنامه نیست. خودتان آن را نصب می‌کنید.

[مجوزهای اشخاص ثالث، نسخه‌های منبع و قدردانی](docs/THIRD-PARTY.fa.md).

## تاریخچه ستاره‌ها

<a href="https://www.star-history.com/#iman/caspian&Date">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/chart?repos=iman%2Fcaspian&type=date&theme=dark&legend=top-left">
    <img alt="نمودار تاریخچه ستاره‌های کاسپین در گیت‌هاب" src="https://api.star-history.com/chart?repos=iman%2Fcaspian&type=date&legend=top-left">
  </picture>
</a>

</div>
