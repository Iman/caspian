<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Licence-and-Credits) | [فارسی](https://github.com/Iman/caspian/wiki/Licence-and-Credits.fa) | [Русский](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ru) | [中文](https://github.com/Iman/caspian/wiki/Licence-and-Credits.zh) | [العربية](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Licence-and-Credits.tr) | [اردو](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ur)

</div>

<div dir="rtl" align="right">

<a id="licence-and-credits"></a>
# پروانه و قدردانی

[ویکی کاسپین](https://github.com/Iman/caspian/wiki/Home.fa)

> این راهنما از README پیشین گرفته شده است. اندازه‌گیری‌ها تاریخ اصلی خود را دارند. جابه‌جایی مستندات به معنی اجرای آزمون تازه نیست.
> [English](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.md) | [فارسی](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.fa.md) | [Русский](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.ru.md) | [中文](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.zh.md)

<a id="licence"></a>
## پروانه

AGPL-3.0-or-later، با سه شرط اضافی بر پایه بخش 7. هر سه شرط از نوعی است که بخش 7 مجاز می‌داند و هیچ‌کدام کاری را که می‌توانید با نرم‌افزار انجام دهید محدود نمی‌کند: اعلان حق نشر، همین انتساب و ارجاعی آشکار به پروژه کاسپین را در هر رابط کاربری حفظ کنید؛ اگر نسخه خود را تغییر داده‌اید، آن را تغییریافته معرفی کنید؛ و نام نویسندگان یا نام پروژه را برای تبلیغ به کار نبرید. این شامل درخواست کمک مالی، حمایت مالی یا کمک‌هزینه (grant) به نام آن‌ها نیز می‌شود. متن کامل در [`LICENSE`](https://github.com/Iman/caspian/blob/main/LICENSE) و شرط‌ها در [`NOTICE`](https://github.com/Iman/caspian/blob/main/NOTICE) آمده است.

شرط سوم فقط استفاده از نام‌ها را محدود می‌کند و نه چیز دیگری را. طبق AGPL همچنان آزادید نرم‌افزار را برای هر هدفی، از جمله هدف تجاری، اجرا، بررسی، تغییر و بازتوزیع کنید. کاری که اجازه ندارید، جمع‌آوری پول به نام نویسندگان است.

چرا AGPL و نه GPL: این برنامه معمولاً به صورت سرویسی به کار می‌رود که دیگران به آن وصل می‌شوند و بخش 13 خلأیی را که GPL ساده باقی می‌گذارد می‌بندد. چرا مجوز آسان‌گیر (permissive) نه: فایل اجرایی به صورت ایستا با کد GPL-3.0 پیوند خورده است: `github.com/enfein/mieru`، `github.com/metacubex/mihomo`، `github.com/sagernet/sing`، `github.com/sagernet/sing-quic` و `github.com/anytls/sing-anytls`. بنابراین اثر ترکیبی باید تحت شرایط خانواده GPL باشد و MIT یا Apache-2.0 برای آن در دسترس نیست. روش‌ها و قالب‌های تازه در نسخه v0.3.0 هستند.

<a id="built-on"></a>
## پایه‌های پروژه

کاسپین مقدار کمی کد در کنار کار دیگران است. موتور آن xray-core است و تجزیه‌کننده لینک‌ها از XTLS است. هیچ‌یک از این دو پروژه کاسپین را تأیید نکرده‌اند. از آن‌ها نام برده شده است چون این کار، کار خود آن‌هاست.

| پروژه | مجوز | کاربرد در کاسپین |
|---|---|---|
| [xray-core](https://github.com/xtls/xray-core) | MPL-2.0 | موتور پروکسی؛ درون همان فرایند پیوند خورده است و برنامه جداگانه‌ای نیست |
| [libXray](https://github.com/XTLS/libXray) | MIT | تجزیه‌کننده لینک‌ها؛ نسخه آن در `third_party/libxray-share/` قرار دارد |
| [REALITY](https://github.com/xtls/reality) | MPL-2.0 | ترابری با استتار TLS |
| [uTLS](https://github.com/refraction-networking/utls) | BSD-3-Clause | تقلید اثر انگشت TLS |
| [quic-go](https://github.com/apernet/quic-go) | MIT | پشته QUIC که Hysteria2 روی آن اجرا می‌شود |
| [sing](https://github.com/sagernet/sing), [sing-quic](https://github.com/sagernet/sing-quic), [sing-anytls](https://github.com/anytls/sing-anytls) | GPL-3.0-or-later | TUIC v5، Hysteria 1 و AnyTLS؛ و دلیل کپی‌لفت بودن این پروژه |
| [amneziawg-go](https://github.com/amnezia-vpn/amneziawg-go) | MIT | AmneziaWG |
| [wireguard-go](https://github.com/WireGuard/wireguard-go) | MIT | WireGuard |
| [Go](https://go.dev/) | BSD-3-Clause | محیط اجرا و کتابخانه استاندارد Go که درون برنامه است |
| [quic-go (sagernet)](https://github.com/SagerNet/quic-go) | MIT | پشته QUIC که TUIC روی آن اجرا می‌شود |
| [mieru](https://github.com/enfein/mieru) | GPL-3.0-or-later | Mieru |
| [mihomo](https://github.com/MetaCubeX/mihomo) | GPL-3.0 | ShadowsocksR |
| [sing-shadowtls](https://github.com/sagernet/sing-shadowtls), [sing-shadowsocks](https://github.com/sagernet/sing-shadowsocks) | GPL-3.0-or-later | ShadowTLS |
| [vaydns](https://github.com/net2share/vaydns) | CC0-1.0 | DNS (dnstt, VayDNS) |
| [kcp-go](https://github.com/xtaci/kcp-go), [smux](https://github.com/xtaci/smux) | MIT | DNS (dnstt, VayDNS) |
| [juicity](https://github.com/juicity/juicity) v0.5.0, Copyright (c) 2023 juicity | AGPL-3.0 | Juicity |
| [daeuniverse/outbound](https://github.com/daeuniverse/outbound) c607702d1c85, Copyright (c) 2022-2024 daeuniverse Organization | AGPL-3.0 | Juicity |
| [netlink](https://github.com/vishvananda/netlink) | Apache-2.0 | رابط‌های شبکه، نشانی‌ها و مسیرها |
| [miekg/dns](https://github.com/miekg/dns) | BSD-3-Clause | پردازش پیام‌های DNS |
| [gorilla/websocket](https://github.com/gorilla/websocket) | BSD-2-Clause | ترابری WebSocket |
| [Wintun](https://www.wintun.net/) | Wintun Prebuilt Binaries License | راه‌انداز تونل امضاشده `wintun.dll` در Windows |
| [.NET runtime and Windows Forms](https://github.com/dotnet/runtime) | MIT؛ برخی فایل‌ها .NET Library License | محیط اجرای مستقل برنامه کمکی و برنامه tray در Windows |
| `System.ServiceProcess.ServiceController` | MIT | کنترل سرویس Windows از `CaspianControl.exe` |

نصب Windows شامل `wintun.dll` است. ساخت دارای SNI در Windows x64 شامل WinDivert هم هست.
کاسپین فایل اجرایی رسمی و امضاشده Wintun 0.14.1 را بدون تغییر توزیع می‌کند.
مجوز آن در [`third_party/wintun/PREBUILT-BINARIES-LICENSE.txt`](https://github.com/Iman/caspian/blob/main/third_party/wintun/PREBUILT-BINARIES-LICENSE.txt) است و هنگام نصب در
`C:\Program Files\Caspian\WINTUN-LICENSE.txt` کپی می‌شود.

`caspian-tethering.exe` و `CaspianControl.exe` برنامه‌های مستقل .NET هستند.
اجزای .NET آن‌ها درون خود فایل اجرایی است و به صورت DLL جداگانه در کنارشان نیست. مجوز و اعلان‌های .NET در `third_party/dotnet/` قرار دارد.
برنامه کمکی Mobile Hotspot، یعنی `caspian-tethering.exe`، همراه کاسپین نصب می‌شود و `Microsoft.Windows.SDK.NET.dll` و `WinRT.Runtime.dll` را از Windows SDK projection در خود دارد. شرایط Microsoft برای این فایل‌ها بازتوزیع آن‌ها را به عنوان بخشی از یک برنامه مجاز می‌داند.

متن کامل پروانه‌ها در `THIRD-PARTY-LICENSES.txt` است. Windows آن را همراه `LICENSE.txt` و `NOTICE.txt` در `C:\Program Files\Caspian` نصب می‌کند. فایل دیسک macOS همین سه فایل را دارد و `Caspian.app` آن‌ها را در `Contents/Resources` نگه می‌دارد. در Linux، نصب‌کننده `LICENSE`، `NOTICE` و `THIRD-PARTY-LICENSES.txt` را در `/usr/local/share/doc/caspian/` می‌نویسد و دستور `caspian licenses` متن‌ها را چاپ می‌کند.

کد Juicity که از پروژه‌های دیگر اقتباس شده و در `internal/outbound/juicity/juicity.go` قرار دارد، فقط زیر AGPL-3.0-only است. برنامه کمکی هات‌اسپات، `caspian-tethering`، برای `Microsoft.Windows.SDK.NET.dll` و `WinRT.Runtime.dll` یک اجازه افزوده بر پایه بند 7 پروانه AGPL دارد. این دو فایل زیر شرایط Microsoft می‌مانند.

کاسپین به `hostapd`، `dnsmasq`، `nftables`، `iw` و `iproute2` روی دستگاه نیز نیاز دارد. این‌ها برنامه‌های جداگانه‌اند و با کاسپین پیوند نمی‌خورند. بنابراین مجوزشان بر مجوز کاسپین اثر ندارد، ولی کاسپین بدون آن‌ها هیچ کاری نمی‌کند.

فایل [`NOTICE`](https://github.com/Iman/caspian/blob/main/NOTICE) سابقه کامل را دارد: همه ماژول‌های درون فایل اجرایی، مجوزی که از فایل مجوز خود هر ماژول خوانده شده و دلیل سازگاری مجوزها.

<!-- SNI upstream credits -->

منابع جعل SNI: [patterniha/SNI-Spoofing](https://github.com/patterniha/SNI-Spoofing) (GPL-3.0)، همراه با WinDivert (LGPL-3.0) در Windows x64.
[مجوزهای اشخاص ثالث، نسخه‌های منبع و قدردانی](https://github.com/Iman/caspian/blob/main/docs/THIRD-PARTY.md).

<a id="sni-idea-acknowledgements"></a>
## قدردانی برای ایده‌های SNI

کاسپین از نویسندگان و مشارکت‌کنندگان این پروژه‌ها نیز برای ایده‌ها و مقایسه‌های پیاده‌سازی که در کار SNI آن مؤثر بوده‌اند قدردانی می‌کند.
کد و فایل‌های اجرایی آن‌ها همراه کاسپین نیست.

- [selfishblackberry177/sni-spoof](https://github.com/selfishblackberry177/sni-spoof): مقایسه هدایت SNI در Go.
- [therealaleph/sni-spoofing-rust](https://github.com/therealaleph/sni-spoofing-rust): پیاده‌سازی SNI در Rust و مقایسه قابلیت‌ها.
- [bol-van/zapret](https://github.com/bol-van/zapret): روش‌های عبور از DPI و عیب‌یابی.
- [ValdikSS/GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI): روش‌های عبور از DPI.
- [Floxu1/UAC-SNI-Spoofer-Android](https://github.com/Floxu1/UAC-SNI-Spoofer-Android): ایده‌هایی برای به‌کارگیری SNI در Android.

کد اقتباس‌شده، مجوز و اعلان‌های بالادستی خود را حفظ می‌کند.
قدردانی برای ایده، اجازه کپی کردن کد نیست و به معنی تأیید هم نیست.
برای نسخه‌های بازبینی‌شده، مجوزها و دامنه استفاده، [قدردانی از اشخاص ثالث](https://github.com/Iman/caspian/wiki/Third-Party-Credits.fa) را ببینید.

<!-- Caspian guide navigation -->

راهنماهای کاسپین: [راه‌اندازی و پروتکل‌های پشتیبانی‌شده](https://github.com/Iman/caspian/wiki/Home.fa) · [جعل SNI برای عبور از DPI: تنظیم و محدودیت‌ها](https://github.com/Iman/caspian/wiki/SNI-Spoofing.fa).

[WinDivert، Basil (basil00)](https://github.com/basil00/WinDivert/tree/v2.2.2): Windows x64, LGPL-3.0.

</div>

<!-- English-source-sha256: e0b8888795b2f111168e7ff666d10a0a8e852355f6c8df8d114344aa753f2f75 -->
